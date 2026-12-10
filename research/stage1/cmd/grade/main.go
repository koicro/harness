// grade は、持ち主が理由を書いた例について、judge の判断の理由が持ち主の理由と同じ根拠を挙げているかを
// モデルに評価させ、結果を JSON Lines に追記する。同じ記録のファイルで実行し直すと、続きから再開する。
// 評価はモデルによる測定であり、持ち主の定義を置き換えない。記録の reason を持ち主が抜き取りで確かめる。
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/koicro/harness/research/stage1/internal/model"
	"github.com/koicro/harness/research/stage1/internal/study"
)

func main() {
	root := flag.String("root", ".", "段階 1 のディレクトリ")
	in := flag.String("in", "results/judgments.jsonl", "判断の記録のファイル")
	out := flag.String("out", "results/grades.jsonl", "理由の評価の記録のファイル")
	spec := flag.String("model", "claude:opus:high", "評価に使うモデル。judge の -model と同じ形")
	limit := flag.Int("max", 0, "この実行で行う評価の上限。0 なら上限なし")
	timeout := flag.Duration("timeout", 5*time.Minute, "1 回の評価の時間の上限")
	flag.Parse()
	if err := run(*root, *in, *out, *spec, *limit, *timeout); err != nil {
		fmt.Fprintln(os.Stderr, "grade:", err)
		os.Exit(1)
	}
}

func run(root, in, out, spec string, limit int, timeout time.Duration) error {
	m, err := model.Parse(spec)
	if err != nil {
		return err
	}
	cases, err := study.LoadCases(filepath.Join(root, "cases.yaml"))
	if err != nil {
		return err
	}
	owner := map[string]string{}
	for _, c := range cases {
		if c.OwnerReason != "" {
			owner[c.ID] = c.OwnerReason
		}
	}
	rs, err := study.LoadResults(in)
	if err != nil {
		return err
	}
	prev, err := study.LoadGrades(out)
	if err != nil {
		return err
	}
	done := map[string]bool{}
	for _, g := range prev {
		if g.Error == "" {
			done[g.Key()] = true
		}
	}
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
	for _, r := range rs {
		or, ok := owner[r.Case]
		if !ok || r.Error != "" {
			continue
		}
		g := study.Grade{Judgment: r.Key(), Grader: m.Name()}
		if done[g.Key()] {
			continue
		}
		if limit > 0 && ran >= limit {
			fmt.Fprintf(os.Stderr, "grade: 評価の上限 %d に達したので止める。同じ -out で実行し直すと続きから再開する\n", limit)
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		jctx, cancel := context.WithTimeout(ctx, timeout)
		a, gerr := m.Judge(jctx, model.Request{Prompt: study.GradePrompt(or, r.Reason), Schema: study.GradeSchema})
		cancel()
		if gerr == nil && !study.Match(a.Verdict).Valid() {
			gerr = fmt.Errorf("応答の verdict %q が same、partial、different のどれでもない", a.Verdict)
		}
		g.At = time.Now().UTC().Format(time.RFC3339)
		if gerr != nil {
			g.Error = gerr.Error()
		} else {
			g.Match, g.Reason = study.Match(a.Verdict), a.Reason
		}
		if err := enc.Encode(g); err != nil {
			return err
		}
		ran++
		fmt.Fprintf(os.Stderr, "%s %s %s\n", g.Judgment, g.Match, g.Error)
		if errors.Is(gerr, model.ErrUsageLimit) {
			return fmt.Errorf("利用量の上限に達したので止める。上限が戻ったら、同じ -out で実行し直す: %w", gerr)
		}
		if gerr != nil {
			failed++
			if failed >= 3 {
				return fmt.Errorf("評価の失敗が 3 回続いたので止める: %w", gerr)
			}
		} else {
			failed = 0
		}
	}
	return nil
}
