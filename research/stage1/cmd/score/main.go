// score は、judge の記録を集計し、Markdown の表を標準出力に書く。
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/koicro/harness/research/stage1/internal/study"
)

func main() {
	root := flag.String("root", ".", "段階 1 のディレクトリ")
	in := flag.String("in", "results/judgments.jsonl", "記録のファイル")
	flag.Parse()
	cases, err := study.LoadCases(filepath.Join(*root, "cases.json"))
	if err == nil {
		var rs []study.Result
		if rs, err = study.LoadResults(*in); err == nil {
			err = report(os.Stdout, cases, rs)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "score:", err)
		os.Exit(1)
	}
}

type group struct{ cond, model string }

func report(w io.Writer, cases []study.Case, rs []study.Result) error {
	byID := map[string]study.Case{}
	for _, c := range cases {
		byID[c.ID] = c
	}
	// cond -> model -> case -> 判断
	v := map[string]map[string]map[string][]study.Verdict{}
	tokens := map[group][2]int{}
	errs := map[group]int{}
	for _, r := range rs {
		if _, ok := byID[r.Case]; !ok {
			continue
		}
		g := group{r.Condition, r.Model}
		if r.Error != "" {
			errs[g]++
			continue
		}
		if v[r.Condition] == nil {
			v[r.Condition] = map[string]map[string][]study.Verdict{}
		}
		if v[r.Condition][r.Model] == nil {
			v[r.Condition][r.Model] = map[string][]study.Verdict{}
		}
		v[r.Condition][r.Model][r.Case] = append(v[r.Condition][r.Model][r.Case], r.Verdict)
		t := tokens[g]
		tokens[g] = [2]int{t[0] + r.InputTok, t[1] + r.OutputTok}
	}
	decided := 0
	for _, c := range cases {
		if _, ok := c.Expected(); ok {
			decided++
		}
	}
	fmt.Fprintf(w, "期待する判断を持ち主が決めた例: %d / %d。決めていない例は、案を期待する判断として採点する。\n\n", decided, len(cases))
	fmt.Fprintln(w, "## 条件とモデルごとの結果")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "一致率は、期待する判断と同じだった判断の割合。「種を除く」は E1〜E3 を種にした例を除いた値で、qdl の条件では E1〜E3 を例として渡すため、こちらを見る。繰り返しの一致は、例ごとの最も多い判断の割合の平均。")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| 条件 | モデル | 判断の数 | エラー | 一致率 | 一致率(種を除く) | 繰り返しの一致 | 入力トークン | 出力トークン |")
	fmt.Fprintln(w, "|---|---|---|---|---|---|---|---|---|")
	for _, cond := range study.SortedKeys(v) {
		for _, m := range study.SortedKeys(v[cond]) {
			var n, hit, nNoSeed, hitNoSeed int
			var modalSum float64
			for id, vs := range v[cond][m] {
				exp, _ := byID[id].Expected()
				_, share := study.Modal(vs)
				modalSum += share
				for _, x := range vs {
					n++
					ok := x == exp
					if ok {
						hit++
					}
					if byID[id].Seed == nil {
						nNoSeed++
						if ok {
							hitNoSeed++
						}
					}
				}
			}
			g := group{cond, m}
			fmt.Fprintf(w, "| %s | %s | %d | %d | %s | %s | %s | %d | %d |\n", cond, m, n, errs[g],
				pct(hit, n), pct(hitNoSeed, nNoSeed), pctf(modalSum/float64(len(v[cond][m]))), tokens[g][0], tokens[g][1])
		}
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "## 一致の度合い(Fleiss の κ)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "モデル間は、各モデルの例ごとの最も多い判断を評価者とみなす。繰り返しは、同じモデルの試行を評価者とみなし、試行の数がそろった例だけで計算する。")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| 条件 | 対象 | κ | 例の数 |")
	fmt.Fprintln(w, "|---|---|---|---|")
	for _, cond := range study.SortedKeys(v) {
		models := study.SortedKeys(v[cond])
		if len(models) >= 2 {
			var rows [][]int
			for _, c := range cases {
				row := make([]int, len(study.Verdicts))
				all := true
				for _, m := range models {
					vs := v[cond][m][c.ID]
					if len(vs) == 0 {
						all = false
						break
					}
					mv, _ := study.Modal(vs)
					row[index(mv)]++
				}
				if all {
					rows = append(rows, row)
				}
			}
			writeKappa(w, cond, "モデル間", rows)
		}
		for _, m := range models {
			rows := trialRows(cases, v[cond][m])
			writeKappa(w, cond, m+" の繰り返し", rows)
		}
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "## 例ごとの判断の分布")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "すべてのモデルと試行を合わせた adopt / reject / hold の数。")
	fmt.Fprintln(w)
	conds := study.SortedKeys(v)
	fmt.Fprintf(w, "| 例 | 軸 | 期待する判断 | %s |\n", strings.Join(conds, " | "))
	fmt.Fprintf(w, "|---|---|---|%s\n", strings.Repeat("---|", len(conds)))
	for _, c := range cases {
		exp, ok := c.Expected()
		label := string(exp)
		if !ok {
			label += "(案)"
		}
		cells := make([]string, len(conds))
		for i, cond := range conds {
			cnt := make([]int, len(study.Verdicts))
			for _, m := range study.SortedKeys(v[cond]) {
				for _, x := range v[cond][m][c.ID] {
					cnt[index(x)]++
				}
			}
			cells[i] = fmt.Sprintf("%d / %d / %d", cnt[0], cnt[1], cnt[2])
		}
		fmt.Fprintf(w, "| %s | %s | %s | %s |\n", c.ID, c.Axis, label, strings.Join(cells, " | "))
	}
	return nil
}

// trialRows は、試行の数が最も多い例と同じ数の試行がある例だけを、κ の行にする。
func trialRows(cases []study.Case, byCase map[string][]study.Verdict) [][]int {
	maxN := 0
	for _, vs := range byCase {
		maxN = max(maxN, len(vs))
	}
	var rows [][]int
	for _, c := range cases {
		vs := byCase[c.ID]
		if len(vs) != maxN || maxN < 2 {
			continue
		}
		row := make([]int, len(study.Verdicts))
		for _, x := range vs {
			row[index(x)]++
		}
		rows = append(rows, row)
	}
	return rows
}

func writeKappa(w io.Writer, cond, label string, rows [][]int) {
	k, ok := study.FleissKappa(rows)
	s := "計算できない"
	if ok {
		s = fmt.Sprintf("%.2f", k)
	}
	fmt.Fprintf(w, "| %s | %s | %s | %d |\n", cond, label, s, len(rows))
}

func index(v study.Verdict) int {
	for i, x := range study.Verdicts {
		if x == v {
			return i
		}
	}
	return len(study.Verdicts) - 1
}

func pct(a, b int) string {
	if b == 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", 100*float64(a)/float64(b))
}

func pctf(f float64) string { return fmt.Sprintf("%.0f%%", 100*f) }
