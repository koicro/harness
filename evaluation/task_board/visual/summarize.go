package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

// Hypothesis は事前に決めた比較。Better が Worse より良い順位を取る試行が多いかを、符号検定で確かめる。
// Sided が false の比較は、差がないことを期待するので両側で出す。
type Hypothesis struct {
	Name, Better, Worse, Claim string
	Sided                      bool
}

// Hypotheses は README の事前に決めた仮説と同じ。
var Hypotheses = []Hypothesis{
	{"H1", "self", "baseline", "画面を自分で見ると、見ないより良くなる", true},
	{"H2", "self", "capture", "効くのは撮る手順ではなく、画像を見ること", true},
	{"H3", "independent", "self", "コードを知らない評価者が見ると、自分で見るより良くなる", true},
	{"H4", "capture", "baseline", "撮る手順だけでは変わらない（差がないことを期待）", false},
}

// Judgments は試行ごと、記号ごとの順位。
type Judgments map[int]map[string]int

// LoadJudgments は判定の TSV（trial、label、rank、problem）を読む。
func LoadJudgments(r io.Reader) (Judgments, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	j := Judgments{}
	for i, line := range splitLines(string(data)) {
		if i == 0 || strings.TrimSpace(line) == "" {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) < 3 {
			return nil, fmt.Errorf("判定の %d 行目: 列が足りない", i+1)
		}
		trial, err := strconv.Atoi(strings.TrimSpace(cols[0]))
		if err != nil {
			return nil, fmt.Errorf("判定の %d 行目: trial: %w", i+1, err)
		}
		rank, err := strconv.Atoi(strings.TrimSpace(cols[2]))
		if err != nil || rank < 1 {
			return nil, fmt.Errorf("判定の %d 行目: rank が 1 以上の整数でない（%q）", i+1, cols[2])
		}
		if j[trial] == nil {
			j[trial] = map[string]int{}
		}
		j[trial][strings.TrimSpace(cols[1])] = rank
	}
	return j, nil
}

// LoadKey は export の key.json を、試行の番号から「記号 → 群」への対応にする。
func LoadKey(path string) (map[int]map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	raw := map[string]map[string]string{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	key := map[int]map[string]string{}
	for name, mapping := range raw {
		trial, err := strconv.Atoi(strings.TrimPrefix(name, "trial-"))
		if err != nil {
			return nil, fmt.Errorf("key.json の %s", name)
		}
		key[trial] = mapping
	}
	return key, nil
}

// Ranks は判定を群の順位に直す。key のすべての試行とすべての記号に順位があることを確かめる。
func Ranks(key map[int]map[string]string, j Judgments) (map[int]map[string]int, error) {
	ranks := map[int]map[string]int{}
	for trial, mapping := range key {
		ranks[trial] = map[string]int{}
		for label, arm := range mapping {
			rank, ok := j[trial][label]
			if !ok {
				return nil, fmt.Errorf("trial-%d の %s に順位がない", trial, label)
			}
			ranks[trial][arm] = rank
		}
	}
	return ranks, nil
}

// SignTest は符号検定の p 値。wins と losses は引き分けを除いた数。
// 片側は「wins がこの数以上になる確率」、両側はその2倍（1 を超えない）で、少ない側から数える。
func SignTest(wins, losses int, oneSided bool) float64 {
	n := wins + losses
	if n == 0 {
		return 1
	}
	tail := func(k int) float64 {
		p := 0.0
		for i := k; i <= n; i++ {
			p += binomial(n, i)
		}
		return p / math.Pow(2, float64(n))
	}
	if oneSided {
		return tail(wins)
	}
	return math.Min(1, 2*tail(max(wins, losses)))
}

func binomial(n, k int) float64 {
	r := 1.0
	for i := 1; i <= k; i++ {
		r = r * float64(n-k+i) / float64(i)
	}
	return r
}

func summarizeCommand(argv []string, w io.Writer) error {
	fs := flag.NewFlagSet("summarize", flag.ExitOnError)
	inputs := fs.String("inputs", "", "記録（JSONL）をカンマで区切る（必須）")
	keyPath := fs.String("key", "", "export の key.json（必須）")
	judgmentsPath := fs.String("judgments", "", "埋めた judgments.tsv（必須）")
	fs.Parse(argv)
	if *inputs == "" || *keyPath == "" || *judgmentsPath == "" {
		return fmt.Errorf("--inputs、--key、--judgments は必須")
	}
	records, err := LoadRecords(strings.Split(*inputs, ","))
	if err != nil {
		return err
	}
	key, err := LoadKey(*keyPath)
	if err != nil {
		return err
	}
	file, err := os.Open(*judgmentsPath)
	if err != nil {
		return err
	}
	defer file.Close()
	judgments, err := LoadJudgments(file)
	if err != nil {
		return err
	}
	return Summarize(w, records, key, judgments)
}

// Summarize は群ごとの結果と仮説の検定を Markdown の表で書く。
func Summarize(w io.Writer, records []Record, key map[int]map[string]string, judgments Judgments) error {
	ranks, err := Ranks(key, judgments)
	if err != nil {
		return err
	}
	digests := map[string]bool{}
	trialsRun := map[int]bool{}
	for _, r := range records {
		trialsRun[r.Trial] = true
		if r.Digest != "" {
			digests[r.Digest] = true
		}
	}
	fmt.Fprintf(w, "判定した試行: %d（走らせた試行 %d。群がそろわない試行は除いた）\n", len(ranks), len(trialsRun))
	if len(digests) > 1 {
		fmt.Fprintf(w, "注意: 依頼と筋書きのハッシュが %d 種類ある（途中で依頼文か筋書きが変わった）\n", len(digests))
	}
	byArm := map[string][]Record{}
	for _, r := range records {
		if _, judged := ranks[r.Trial]; judged {
			byArm[r.Arm] = append(byArm[r.Arm], r)
		}
	}
	fmt.Fprintln(w, "\n| 群 | 平均順位 | 機能の検査に合格 | はみ出した画面 | 24px 未満の操作要素 | 切れた文字 | 開いた画像（平均） | 撮影（平均） | 約束違反 | 費用の平均（USD） |")
	fmt.Fprintln(w, "|---|---|---|---|---|---|---|---|---|---|")
	for _, arm := range append([]string{"start"}, Arms...) {
		rs := byArm[arm]
		if len(rs) == 0 {
			continue
		}
		var rankSum, images, captures, cost float64
		var pass, overflow, small, clipped, violations int
		for _, r := range rs {
			rankSum += float64(ranks[r.Trial][arm])
			if r.Functional == "pass" {
				pass++
			}
			overflow += r.OverflowShots
			small += r.SmallTargets
			clipped += r.Clipped
			images += float64(r.ImagesRead)
			captures += float64(r.CaptureCalls)
			cost += r.Cost + r.EvaluatorCost
			if Violates(r) {
				violations++
			}
		}
		n := float64(len(rs))
		mean := fmt.Sprintf("%.2f", rankSum/n)
		if arm == "start" {
			mean = "−"
		}
		fmt.Fprintf(w, "| %s | %s | %d/%d | %d | %d | %d | %.1f | %.1f | %d | %.2f |\n", arm, mean, pass, len(rs),
			overflow, small, clipped, images/n, captures/n, violations, cost/n)
	}
	fmt.Fprintln(w, "\n| 仮説 | 比較 | 良い | 同じ | 悪い | p（符号検定） |")
	fmt.Fprintln(w, "|---|---|---|---|---|---|")
	for _, h := range Hypotheses {
		wins, ties, losses := 0, 0, 0
		for _, arms := range ranks {
			better, ok1 := arms[h.Better]
			worse, ok2 := arms[h.Worse]
			switch {
			case !ok1 || !ok2:
			case better < worse:
				wins++
			case better == worse:
				ties++
			default:
				losses++
			}
		}
		sided := "片側"
		if !h.Sided {
			sided = "両側"
		}
		fmt.Fprintf(w, "| %s %s | %s と %s | %d | %d | %d | %.3f（%s） |\n", h.Name, h.Claim, h.Better, h.Worse,
			wins, ties, losses, SignTest(wins, losses, h.Sided), sided)
	}
	return nil
}

// Violates は、群の約束が守られなかったか。画像を開いてはいけない群が開いた、
// 画像を見る群が1枚も開かなかった、撮影する群が1度も撮らなかった。
func Violates(r Record) bool {
	switch r.Arm {
	case "self":
		return r.ImagesRead == 0 || r.CaptureCalls == 0
	case "capture":
		return r.ImagesRead > 0 || r.CaptureCalls == 0
	case "baseline", "independent", "start":
		return r.ImagesRead > 0
	}
	return false
}
