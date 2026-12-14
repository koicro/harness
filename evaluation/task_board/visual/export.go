package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/koicro/harness/evaluation/internal/evalutil"
)

// Labels は群を伏せる記号。
var Labels = []string{"W", "X", "Y", "Z", "V", "U"}

// JudgeInstructions は判定者への説明（事前に固定）。書き出しの JUDGE.md になる。
func JudgeInstructions(task string) string {
	return "# 判定の手順\n\n" +
		"各 trial-N/ には、同じ実装（start）から別々に仕上げた版が、記号（" + strings.Join(Labels[:len(Arms)], "、") +
		"）を付けて並んでいます。記号と仕上げ方の対応は key.json にあり、判定が終わるまで開きません。" +
		"index.html をブラウザで開くと、状態ごとに横に並べて見られます。start は仕上げる前の版で、比べる基準として見せています。\n\n" +
		"利用者は、この画面で次のことをしたいとします。\n\n> " + strings.ReplaceAll(Goal(task), "\n", "\n> ") + "\n\n" +
		"## 判定すること\n\n" +
		"1. trial ごとに、記号の版を、利用者にとって見やすく使いやすい順に 1 から順位を付ける（1 が最も良い）。" +
		"差が分からない版は同じ順位にしてよい。\n" +
		"2. 各版で、利用者がつまずく問題のうち最も重いものを1つ、短く書く（なければ「なし」）。\n\n" +
		"観点は次のとおり。どの観点を重く見るかは判定者に任せる。\n\n" + Rubric + "\n\n" +
		"機能が正しいか（保存できるか、など）は別に機械で検査するので、画面から分かる範囲で判断してください。\n\n" +
		"## 書き方\n\n" +
		"judgments.tsv の各行の rank と problem を埋めます。列はタブで区切ります。\n"
}

func exportCommand(argv []string) error {
	fs := flag.NewFlagSet("export", flag.ExitOnError)
	inputs := fs.String("inputs", "", "記録（JSONL）をカンマで区切る（必須）")
	runs := fs.String("runs", "", "run の --runs（必須）")
	dir := fs.String("dir", "", "書き出し先（必須。空であること）")
	seed := fs.Int64("seed", 1, "記号の割り当ての乱数の種")
	fs.Parse(argv)
	if *inputs == "" || *runs == "" || *dir == "" {
		return fmt.Errorf("--inputs、--runs、--dir は必須")
	}
	records, err := LoadRecords(strings.Split(*inputs, ","))
	if err != nil {
		return err
	}
	if entries, err := os.ReadDir(*dir); err == nil && len(entries) > 0 {
		return fmt.Errorf("%s は空でない", *dir)
	}
	task, err := LoadTask()
	if err != nil {
		return err
	}
	trials := CompleteTrials(records)
	if len(trials) == 0 {
		return fmt.Errorf("すべての群がそろった試行がない")
	}
	rng := rand.New(rand.NewSource(*seed))
	key := evalutil.NewOrderedMap()
	tsv := []string{"trial\tlabel\trank\tproblem"}
	for _, trial := range trials {
		name := fmt.Sprintf("trial-%d", trial)
		order := rng.Perm(len(Arms))
		mapping := evalutil.NewOrderedMap()
		columns := []string{"start"}
		if err := copyShots(filepath.Join(*runs, name, "start", "shots"), filepath.Join(*dir, name, "start")); err != nil {
			return err
		}
		for i, armIndex := range order {
			label, arm := Labels[i], Arms[armIndex]
			mapping.Set(label, arm)
			columns = append(columns, label)
			if err := copyShots(filepath.Join(*runs, name, arm, "final-shots"), filepath.Join(*dir, name, label)); err != nil {
				return err
			}
			tsv = append(tsv, fmt.Sprintf("%d\t%s\t\t", trial, label))
		}
		key.Set(name, mapping)
		if err := os.WriteFile(filepath.Join(*dir, name, "index.html"), []byte(compareHTML(name, columns)), 0o644); err != nil {
			return err
		}
	}
	encoded, err := json.MarshalIndent(key, "", "  ")
	if err != nil {
		return err
	}
	files := map[string]string{
		"key.json":        string(encoded) + "\n",
		"judgments.tsv":   strings.Join(tsv, "\n") + "\n",
		"JUDGE.md":        JudgeInstructions(task),
		"states.md":       StatesMarkdown(),
		"export-seed.txt": fmt.Sprintln(*seed),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(*dir, name), []byte(content), 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("%d 試行を %s に書き出した。key.json は判定が終わるまで開かない。\n", len(trials), *dir)
	return nil
}

// copyShots は画像と states.md だけを写す（計測の capture.json は判定者に見せない）。
func copyShots(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".png") {
			if err := evalutil.CopyFile(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}

func compareHTML(title string, columns []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<!doctype html><meta charset=\"utf-8\"><title>%s</title>\n", html.EscapeString(title))
	b.WriteString("<style>body{font-family:sans-serif;margin:16px}table{border-collapse:collapse}" +
		"td,th{border:1px solid #ccc;padding:6px;vertical-align:top}th{position:sticky;top:0;background:#fff}" +
		"img{width:100%;min-width:260px;max-width:520px;display:block}</style>\n")
	for _, vp := range Viewports {
		fmt.Fprintf(&b, "<h2>%s（幅 %dpx）</h2>\n<table><tr><th>状態</th>", vp.Name, vp.Width)
		for _, c := range columns {
			fmt.Fprintf(&b, "<th>%s</th>", html.EscapeString(c))
		}
		b.WriteString("</tr>\n")
		for _, s := range States {
			fmt.Fprintf(&b, "<tr><th>%s<br><small>%s</small></th>", s.Name, html.EscapeString(s.Description))
			for _, c := range columns {
				file := fmt.Sprintf("%s/%s-%s.png", c, s.Name, vp.Name)
				fmt.Fprintf(&b, "<td><a href=\"%s\"><img src=\"%s\" alt=\"%s\"></a></td>", file, file, file)
			}
			b.WriteString("</tr>\n")
		}
		b.WriteString("</table>\n")
	}
	return b.String()
}

// Record は記録の1行のうち、集計に使う欄。
type Record struct {
	Trial         int     `json:"trial"`
	Arm           string  `json:"arm"`
	Digest        string  `json:"digest"`
	Error         string  `json:"error"`
	Stopped       string  `json:"stopped"`
	TimedOut      bool    `json:"timed_out"`
	Functional    string  `json:"functional"`
	OverflowShots int     `json:"overflow_shots"`
	SmallTargets  int     `json:"small_targets"`
	Clipped       int     `json:"clipped"`
	CaptureErrors int     `json:"capture_errors"`
	ImagesRead    int     `json:"images_read"`
	CaptureCalls  int     `json:"capture_calls"`
	Cost          float64 `json:"cost_usd"`
	EvaluatorCost float64 `json:"evaluator_cost_usd"`
	Turns         float64 `json:"turns"`
}

// Usable は、群の比較に使える（失敗も途中停止もしていない）か。
func (r Record) Usable() bool { return r.Error == "" && r.Stopped == "" && !r.TimedOut }

// LoadRecords は記録を読む。同じ試行と群が2度あれば、後のものを使う（走らせ直した場合）。
func LoadRecords(paths []string) ([]Record, error) {
	byKey := map[string]int{}
	var records []Record
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		for i, line := range splitLines(string(data)) {
			if strings.TrimSpace(line) == "" {
				continue
			}
			var r Record
			if err := json.Unmarshal([]byte(line), &r); err != nil {
				return nil, fmt.Errorf("%s:%d: %w", path, i+1, err)
			}
			key := fmt.Sprintf("%d/%s", r.Trial, r.Arm)
			if j, ok := byKey[key]; ok {
				records[j] = r
				continue
			}
			byKey[key] = len(records)
			records = append(records, r)
		}
	}
	return records, nil
}

// CompleteTrials は、start とすべての群が使える試行の番号を返す。
// 1つの群でも失敗した試行は、群の比較が対にならないので丸ごと除く（除いた数は summarize が出す）。
func CompleteTrials(records []Record) []int {
	usable := map[int]map[string]bool{}
	for _, r := range records {
		if !r.Usable() {
			continue
		}
		if usable[r.Trial] == nil {
			usable[r.Trial] = map[string]bool{}
		}
		usable[r.Trial][r.Arm] = true
	}
	var trials []int
	for trial, arms := range usable {
		complete := arms["start"]
		for _, arm := range Arms {
			complete = complete && arms[arm]
		}
		if complete {
			trials = append(trials, trial)
		}
	}
	sort.Ints(trials)
	return trials
}
