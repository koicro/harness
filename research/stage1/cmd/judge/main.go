// judge は、例ごと、条件ごと、モデルごとに判断を頼み、結果を JSON Lines に追記する。
// 同じ記録のファイルで実行し直すと、エラーなく終わった試行を飛ばして続きから再開する。
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/koicro/harness/research/stage1/internal/model"
	"github.com/koicro/harness/research/stage1/internal/study"
)

type list []string

func (l *list) String() string     { return strings.Join(*l, ",") }
func (l *list) Set(s string) error { *l = append(*l, s); return nil }

func main() {
	var models, plugins list
	root := flag.String("root", ".", "段階 1 のディレクトリ(cases.yaml、cases/、definitions/ がある場所)")
	out := flag.String("out", "results/judgments.jsonl", "記録のファイル")
	conds := flag.String("conditions", strings.Join(study.DefaultConditions, ","), "判断の条件(カンマ区切り)。"+strings.Join(study.Conditions, "、")+" から選ぶ")
	only := flag.String("cases", "", "対象の例の ID(カンマ区切り)。空ならすべて")
	trials := flag.Int("trials", 3, "条件とモデルの組ごとの試行の数")
	limit := flag.Int("max", 0, "この実行で行う試行の上限。0 なら上限なし")
	timeout := flag.Duration("timeout", 5*time.Minute, "1 回の判断の時間の上限")
	dry := flag.Bool("dry-run", false, "モデルを呼ばず、最初の試行のプロンプトを表示する")
	flag.Var(&models, "model", "モデル。claude:<モデル>:<effort> か cmd:<名前>:<コマンド>。繰り返して指定する")
	flag.Var(&plugins, "plugin-dir", "skill の条件で読み込むプラグインのディレクトリ。繰り返して指定する")
	flag.Parse()
	if err := run(*root, *out, *conds, *only, *trials, *limit, *timeout, *dry, models, plugins); err != nil {
		fmt.Fprintln(os.Stderr, "judge:", err)
		os.Exit(1)
	}
}

func run(root, out, conds, only string, trials, limit int, timeout time.Duration, dry bool, specs, plugins []string) error {
	if len(specs) == 0 && !dry {
		return errors.New("-model を 1 つ以上指定する")
	}
	cases, err := study.LoadCases(filepath.Join(root, "cases.yaml"))
	if err != nil {
		return err
	}
	if only != "" {
		want := map[string]bool{}
		for _, id := range strings.Split(only, ",") {
			want[strings.TrimSpace(id)] = true
		}
		var sel []study.Case
		for _, c := range cases {
			if want[c.ID] {
				sel = append(sel, c)
				delete(want, c.ID)
			}
		}
		if len(want) > 0 {
			return fmt.Errorf("cases.yaml にない例: %v", study.SortedKeys(want))
		}
		cases = sel
	}
	var ms []model.Model
	for _, s := range specs {
		m, err := model.Parse(s)
		if err != nil {
			return err
		}
		ms = append(ms, m)
	}
	criteria := map[string]string{}
	condList := strings.Split(conds, ",")
	needPlugins := false
	for _, c := range condList {
		needPlugins = needPlugins || study.UsesPlugins(c)
	}
	var pluginHash string
	if needPlugins {
		if len(plugins) == 0 {
			return errors.New("skill の条件には -plugin-dir でプラグインを指定する")
		}
		for i, d := range plugins {
			abs, err := filepath.Abs(d)
			if err != nil {
				return err
			}
			plugins[i] = abs
		}
		if pluginHash, err = hashDirs(plugins); err != nil {
			return err
		}
	}
	for _, c := range condList {
		s, err := study.Criteria(filepath.Join(root, "definitions"), c)
		if err != nil {
			return err
		}
		criteria[c] = s
	}
	if dry {
		p, err := study.Prompt(filepath.Join(root, "cases"), cases[0], criteria[condList[0]])
		if err != nil {
			return err
		}
		fmt.Println(p)
		return nil
	}
	prev, err := study.LoadResults(out)
	if err != nil {
		return err
	}
	done := study.Done(prev)
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(out, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ran, failed := 0, 0
	// 試行の番号を外側に置き、途中で止まっても、すべての組の試行の数がそろうようにする
	for t := 1; t <= trials; t++ {
		for _, m := range ms {
			for _, cond := range condList {
				for _, c := range cases {
					key := study.Key(c.ID, cond, m.Name(), t)
					if done[key] {
						continue
					}
					if limit > 0 && ran >= limit {
						fmt.Fprintf(os.Stderr, "judge: 試行の上限 %d に達したので止める。同じ -out で実行し直すと続きから再開する\n", limit)
						return nil
					}
					if ctx.Err() != nil {
						return ctx.Err()
					}
					prompt, err := study.Prompt(filepath.Join(root, "cases"), c, criteria[cond])
					if err != nil {
						return err
					}
					jctx, cancel := context.WithTimeout(ctx, timeout)
					req := model.Request{Prompt: prompt, Schema: study.ResponseSchema}
					if study.UsesPlugins(cond) {
						req.PluginDirs = plugins
					}
					a, jerr := m.Judge(jctx, req)
					cancel()
					if jerr == nil && !study.Verdict(a.Verdict).Valid() {
						jerr = fmt.Errorf("応答の verdict %q が adopt、reject、hold のどれでもない", a.Verdict)
					}
					r := study.Result{Case: c.ID, Condition: cond, Model: m.Name(), Trial: t,
						Verdict: study.Verdict(a.Verdict), Reason: a.Reason, InputTok: a.InputTok,
						OutputTok: a.OutputTok, DurationMS: a.Duration.Milliseconds(),
						At: time.Now().UTC().Format(time.RFC3339), Loaded: (*study.Loaded)(a.Loaded), SkillsUsed: a.SkillsUsed}
					if study.UsesPlugins(cond) {
						r.PluginHash = pluginHash
					}
					if jerr != nil {
						r.Verdict, r.Error = "", jerr.Error()
					}
					if err := enc.Encode(r); err != nil {
						return err
					}
					ran++
					fmt.Fprintf(os.Stderr, "%s %s\n", key, orErr(r))
					if errors.Is(jerr, model.ErrUsageLimit) {
						return fmt.Errorf("利用量の上限に達したので止める。上限が戻ったら、同じ -out で実行し直す: %w", jerr)
					}
					if jerr != nil {
						failed++
						if failed >= 3 {
							return fmt.Errorf("判断の失敗が 3 回続いたので止める: %w", jerr)
						}
					} else {
						failed = 0
					}
				}
			}
		}
	}
	return nil
}

func orErr(r study.Result) string {
	if r.Error != "" {
		return "エラー: " + r.Error
	}
	return string(r.Verdict)
}

// hashDirs は、ディレクトリの中のファイルの相対パスと中身から、SHA-256 の値を作る。
func hashDirs(dirs []string) (string, error) {
	h := sha256.New()
	for _, d := range dirs {
		err := filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if e.IsDir() {
				if e.Name() == ".git" {
					return filepath.SkipDir
				}
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(d, p)
			fmt.Fprintf(h, "%s\x00%d\x00", filepath.ToSlash(rel), len(b))
			h.Write(b)
			return nil
		})
		if err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(h.Sum(nil))[:16], nil
}
