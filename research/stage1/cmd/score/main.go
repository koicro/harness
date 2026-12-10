// score は、judge の記録を集計し、Markdown の表を標準出力に書く。
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/koicro/harness/research/stage1/internal/study"
)

func main() {
	root := flag.String("root", ".", "段階 1 のディレクトリ")
	in := flag.String("in", "results/judgments.jsonl", "記録のファイル")
	grades := flag.String("grades", "results/grades.jsonl", "理由の評価の記録のファイル。なければ理由の節を出さない")
	flag.Parse()
	cases, err := study.LoadCases(filepath.Join(*root, "cases.yaml"))
	if err == nil {
		var rs []study.Result
		if rs, err = study.LoadResults(*in); err == nil {
			if err = report(os.Stdout, cases, rs); err == nil {
				var gs []study.Grade
				if gs, err = study.LoadGrades(*grades); err == nil && len(gs) > 0 {
					reportGrades(os.Stdout, cases, rs, gs)
				}
			}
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
	fmt.Fprintln(w, "一致率は、期待する判断と同じだった判断の割合。「種を除く」は E1〜E3 を種にした例を除いた値で、qdl の条件では E1〜E3 を例として渡すため、こちらを見る。「hard」は、基準なしでは持ち主と違う判断をしやすいと考えて足した例だけの値。繰り返しの一致は、例ごとの最も多い判断の割合の平均。")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| 条件 | モデル | 判断の数 | エラー | 一致率 | 一致率(種を除く) | 一致率(hard) | 繰り返しの一致 | 入力トークン | 出力トークン |")
	fmt.Fprintln(w, "|---|---|---|---|---|---|---|---|---|---|")
	for _, cond := range study.SortedKeys(v) {
		for _, m := range study.SortedKeys(v[cond]) {
			var n, hit, nNoSeed, hitNoSeed, nHard, hitHard int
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
					if byID[id].Set == "hard" {
						nHard++
						if ok {
							hitHard++
						}
					}
					if byID[id].Seed == "" {
						nNoSeed++
						if ok {
							hitNoSeed++
						}
					}
				}
			}
			g := group{cond, m}
			fmt.Fprintf(w, "| %s | %s | %d | %d | %s | %s | %s | %s | %d | %d |\n", cond, m, n, errs[g],
				pct(hit, n), pct(hitNoSeed, nNoSeed), pct(hitHard, nHard), pctf(modalSum/float64(len(v[cond][m]))), tokens[g][0], tokens[g][1])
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
	reportLoaded(w, rs)
	return nil
}

// reportLoaded は、判断した環境が読み込んだものと、判断の途中で読んだスキルを、条件とモデルごとにまとめる。
// 読み込んだものを記録していない判断しかなければ、節を出さない。
func reportLoaded(w io.Writer, rs []study.Result) {
	type agg struct {
		n, recorded, usedAny int
		loaded, used         map[string]int
	}
	byGroup := map[group]*agg{}
	var keys []group
	for _, r := range rs {
		if r.Error != "" {
			continue
		}
		g := group{r.Condition, r.Model}
		a := byGroup[g]
		if a == nil {
			a = &agg{loaded: map[string]int{}, used: map[string]int{}}
			byGroup[g] = a
			keys = append(keys, g)
		}
		a.n++
		if r.Loaded != nil {
			a.recorded++
			desc := fmt.Sprintf("CLI %s、プラグイン %s、MCP %s", r.Loaded.CLIVersion, joinOr(r.Loaded.Plugins, " "), joinOr(r.Loaded.MCPServers, " "))
			if r.PluginHash != "" {
				desc += "、プラグインの版 " + r.PluginHash
			}
			a.loaded[desc]++
		}
		if len(r.SkillsUsed) > 0 {
			a.usedAny++
		}
		for _, s := range r.SkillsUsed {
			a.used[s]++
		}
	}
	any := false
	for _, a := range byGroup {
		any = any || a.recorded > 0
	}
	if !any {
		return
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].cond != keys[j].cond {
			return keys[i].cond < keys[j].cond
		}
		return keys[i].model < keys[j].model
	})
	fmt.Fprintln(w)
	fmt.Fprintln(w, "## 読み込んだものと読んだスキル")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "読み込んだものは、Claude Code が起動時に報告した一覧で、組み込みのプラグインも含む。同じ条件とモデルで一覧が違う判断があれば、別の行になる。「スキルを読んだ判断」は、判断の途中で Skill ツールを 1 回以上呼んだ判断の割合。")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| 条件 | モデル | 判断の数 | 記録あり | 読み込んだもの | スキルを読んだ判断 | 読んだスキル |")
	fmt.Fprintln(w, "|---|---|---|---|---|---|---|")
	for _, g := range keys {
		a := byGroup[g]
		var loaded []string
		for _, d := range study.SortedKeys(a.loaded) {
			loaded = append(loaded, fmt.Sprintf("%s(%d)", d, a.loaded[d]))
		}
		var used []string
		for _, s := range study.SortedKeys(a.used) {
			used = append(used, fmt.Sprintf("%s(%d)", s, a.used[s]))
		}
		fmt.Fprintf(w, "| %s | %s | %d | %d | %s | %s | %s |\n", g.cond, g.model, a.n, a.recorded,
			joinOr(loaded, "<br>"), pct(a.usedAny, a.n), joinOr(used, "<br>"))
	}
}

func joinOr(s []string, sep string) string {
	if len(s) == 0 {
		return "なし"
	}
	return strings.Join(s, sep)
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

// reportGrades は、持ち主が理由を書いた例について、判断の理由が同じ根拠を挙げた割合を書く。
func reportGrades(w io.Writer, cases []study.Case, rs []study.Result, gs []study.Grade) {
	byID := map[string]study.Case{}
	for _, c := range cases {
		byID[c.ID] = c
	}
	byKey := map[string]study.Result{}
	for _, r := range rs {
		byKey[r.Key()] = r
	}
	type row struct{ n, same, partial, different, both int }
	rows := map[group]*row{}
	graders := map[string]bool{}
	for _, g := range gs {
		r, ok := byKey[g.Judgment]
		if !ok || g.Error != "" {
			continue
		}
		graders[g.Grader] = true
		k := group{r.Condition, r.Model}
		if rows[k] == nil {
			rows[k] = &row{}
		}
		x := rows[k]
		x.n++
		switch g.Match {
		case study.Same:
			x.same++
		case study.Partial:
			x.partial++
		case study.Different:
			x.different++
		}
		if exp, _ := byID[r.Case].Expected(); exp == r.Verdict && g.Match == study.Same {
			x.both++
		}
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "## 理由の一致")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "持ち主が理由を書いた例について、判断の理由が持ち主の理由と同じ根拠を挙げたかを、モデル(%s)が評価した。評価は測定であり、記録の reason を抜き取りで確かめる。「判定と理由」は、判定が一致し、理由も same の割合。\n\n", strings.Join(study.SortedKeys(graders), "、"))
	fmt.Fprintln(w, "| 条件 | モデル | 評価の数 | same | partial | different | 判定と理由 |")
	fmt.Fprintln(w, "|---|---|---|---|---|---|---|")
	keys := make([]string, 0, len(rows))
	idx := map[string]group{}
	for k := range rows {
		s := k.cond + "\x00" + k.model
		keys = append(keys, s)
		idx[s] = k
	}
	sort.Strings(keys)
	for _, s := range keys {
		k, x := idx[s], rows[idx[s]]
		fmt.Fprintf(w, "| %s | %s | %d | %s | %s | %s | %s |\n", k.cond, k.model, x.n, pct(x.same, x.n), pct(x.partial, x.n), pct(x.different, x.n), pct(x.both, x.n))
	}
}
