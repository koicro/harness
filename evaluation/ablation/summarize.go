package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// Summarize は run の結果（JSONL）を、課題と版ごとの合格数の表にする。
func Summarize(w io.Writer, paths []string) error {
	var records []map[string]any
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		scanner := bufio.NewScanner(f)
		scanner.Buffer(make([]byte, 1<<20), 64<<20)
		for scanner.Scan() {
			if strings.TrimSpace(scanner.Text()) == "" {
				continue
			}
			var record map[string]any
			if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
				f.Close()
				return fmt.Errorf("%s: %w", path, err)
			}
			records = append(records, record)
		}
		f.Close()
		if err := scanner.Err(); err != nil {
			return err
		}
	}
	str := func(r map[string]any, key string) string { s, _ := r[key].(string); return s }
	num := func(r map[string]any, key string) float64 { n, _ := r[key].(float64); return n }
	passed := func(r map[string]any) bool { b, _ := r["pass"].(bool); return b }
	checks := func(r map[string]any) []map[string]any {
		raw, _ := r["checks"].([]any)
		out := make([]map[string]any, 0, len(raw))
		for _, c := range raw {
			if m, ok := c.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	}
	unique := func(values []string) []string {
		seen := map[string]bool{}
		var out []string
		for _, v := range values {
			if !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		}
		return out
	}
	var armList, taskList []string
	for _, r := range records {
		armList = append(armList, str(r, "arm"))
		taskList = append(taskList, str(r, "task"))
	}
	arms := unique(armList)
	sort.SliceStable(taskList, func(i, j int) bool { return taskList[i] < taskList[j] })
	tasks := unique(taskList)
	cells := map[[2]string][]map[string]any{}
	byArm := map[string][]map[string]any{}
	for _, r := range records {
		key := [2]string{str(r, "task"), str(r, "arm")}
		cells[key] = append(cells[key], r)
		byArm[str(r, "arm")] = append(byArm[str(r, "arm")], r)
	}
	countPass := func(runs []map[string]any) string {
		n := 0
		for _, r := range runs {
			if passed(r) {
				n++
			}
		}
		return fmt.Sprintf("%d/%d", n, len(runs))
	}
	header := func(first, second string) {
		fmt.Fprintf(w, "| %s | %s | %s |\n", first, second, strings.Join(arms, " | "))
		fmt.Fprintln(w, "|---|---|"+strings.Repeat("---|", len(arms)))
	}

	fmt.Fprint(w, "## 課題ごとの合格数（すべての採点項目に合格した回数 / 試行回数）\n\n")
	header("課題", "主に測る Skill")
	for _, task := range tasks {
		skill := ""
		for _, r := range records {
			if str(r, "task") == task {
				skill = str(r, "skill")
				break
			}
		}
		row := make([]string, len(arms))
		for i, arm := range arms {
			if runs := cells[[2]string{task, arm}]; len(runs) > 0 {
				row[i] = countPass(runs)
			} else {
				row[i] = "-"
			}
		}
		fmt.Fprintf(w, "| %s | %s | %s |\n", task, skill, strings.Join(row, " | "))
	}
	totals := make([]string, len(arms))
	for i, arm := range arms {
		totals[i] = countPass(byArm[arm])
	}
	fmt.Fprintf(w, "| 合計 | | %s |\n", strings.Join(totals, " | "))

	fmt.Fprint(w, "\n## 採点項目ごとの合格数\n\n")
	header("課題", "項目")
	for _, task := range tasks {
		var names []string
		for _, r := range records {
			if str(r, "task") == task {
				for _, c := range checks(r) {
					names = append(names, str(c, "name"))
				}
			}
		}
		for _, name := range unique(names) {
			row := make([]string, len(arms))
			for i, arm := range arms {
				total, ok := 0, 0
				for _, r := range cells[[2]string{task, arm}] {
					for _, c := range checks(r) {
						if str(c, "name") == name {
							total++
							if b, _ := c["pass"].(bool); b {
								ok++
							}
						}
					}
				}
				if total > 0 {
					row[i] = fmt.Sprintf("%d/%d", ok, total)
				} else {
					row[i] = "-"
				}
			}
			fmt.Fprintf(w, "| %s | %s | %s |\n", task, name, strings.Join(row, " | "))
		}
	}

	fmt.Fprint(w, "\n## 起動した Skill（各試行で最初に起動したもの）と実行の規模\n\n")
	fmt.Fprintln(w, "| 版 | 最初に起動した Skill | 平均ターン数 | 平均所要秒 | 合計費用（USD） | 時間切れ |")
	fmt.Fprintln(w, "|---|---|---|---|---|---|")
	for _, arm := range arms {
		runs := byArm[arm]
		var firsts []string
		counts := map[string]int{}
		var turns, seconds, cost float64
		timeouts := 0
		for _, r := range runs {
			first := "(none)"
			if skills, _ := r["skills"].([]any); len(skills) > 0 {
				first, _ = skills[0].(string)
			}
			if counts[first] == 0 {
				firsts = append(firsts, first)
			}
			counts[first]++
			turns += num(r, "turns")
			seconds += num(r, "wall_s")
			cost += num(r, "cost_usd")
			if truthy(r["timed_out"]) {
				timeouts++
			}
		}
		sort.SliceStable(firsts, func(i, j int) bool { return counts[firsts[i]] > counts[firsts[j]] })
		parts := make([]string, len(firsts))
		for i, f := range firsts {
			parts[i] = fmt.Sprintf("%s %d", f, counts[f])
		}
		n := float64(len(runs))
		fmt.Fprintf(w, "| %s | %s | %.1f | %.0f | %.2f | %d |\n",
			arm, strings.Join(parts, ", "), turns/n, seconds/n, cost, timeouts)
	}
	return nil
}
