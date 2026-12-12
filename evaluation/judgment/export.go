package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/koicro/harness/evaluation/internal/evalutil"
)

func exportCommand(argv []string) error {
	fs := flag.NewFlagSet("export", flag.ExitOnError)
	inputs := fs.String("inputs", "", "run の --out をカンマで区切る（必須）")
	dir := fs.String("dir", "", "書き出し先（リポジトリの外に置く。必須）")
	seed := fs.Int64("seed", 0, "並べ替えの乱数の種")
	fs.Parse(argv)
	if *inputs == "" || *dir == "" {
		return fmt.Errorf("--inputs と --dir は必須")
	}
	// Python の random.Random は負の種を絶対値で使う。
	abs := uint64(*seed)
	if *seed < 0 {
		abs = uint64(-*seed)
	}
	return Export(strings.Split(*inputs, ","), *dir, abs)
}

// jsonLines は JSON Lines の文字列を行に分ける。報告に U+2028 や U+0085 がそのまま入っても行を分けないよう、
// 改行（\n）でだけ分け、行末の \r は除く。
func jsonLines(text string) []string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, "\r")
	}
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// exportRecord は書き出しに使う記録の欄。
type exportRecord struct {
	Plugin, Condition       json.RawMessage
	Trial                   json.RawMessage
	Report, PolicyDiff      *string
	label, condition, trial string
	broken                  bool
}

func readRecords(paths []string) ([]exportRecord, error) {
	var records []exportRecord
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		for _, line := range jsonLines(string(data)) {
			if strings.TrimSpace(line) == "" {
				continue
			}
			var raw map[string]json.RawMessage
			if err := json.Unmarshal([]byte(line), &raw); err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			var fields struct {
				Plugin      string  `json:"plugin"`
				Condition   string  `json:"condition"`
				Trial       float64 `json:"trial"`
				Report      *string `json:"report"`
				PolicyDiff  *string `json:"policy_diff"`
				RateLimited any     `json:"rate_limited"`
				NoModelCall any     `json:"no_model_call"`
				TimedOut    any     `json:"timed_out"`
			}
			if err := json.Unmarshal([]byte(line), &fields); err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			_, hasError := raw["error"]
			records = append(records, exportRecord{
				Plugin: raw["plugin"], Condition: raw["condition"], Trial: raw["trial"],
				Report: fields.Report, PolicyDiff: fields.PolicyDiff,
				label: fields.Plugin, condition: fields.Condition,
				trial: strconv.FormatFloat(fields.Trial, 'f', -1, 64),
				// 作業が途中で止まった試行は判定しない。
				broken: hasError || evalutil.Truthy(fields.RateLimited) || evalutil.Truthy(fields.NoModelCall) ||
					evalutil.Truthy(fields.TimedOut),
			})
		}
	}
	return records, nil
}

// Blinder は、報告に出た群の名前と試行の番号を伏せる。
// 報告に作業ディレクトリやプラグインのパス、版（0.7.2-g1 など）が出ると群が分かるので、前後が英数字でない
// 群の名前を伏せる。試行の番号も、条件と合わせると群を絞れることがある（試行 5〜10 が一部の群だけなど）ので伏せる。
type Blinder struct {
	labels []string
	// Hidden は伏せた箇所の前後の文字（表示して目で確かめるためのもの）。
	Hidden []string
}

// NewBlinder は labels を伏せる Blinder を作る。長い名前を先に試す。
func NewBlinder(labels []string) *Blinder {
	sorted := append([]string{}, labels...)
	sort.SliceStable(sorted, func(i, j int) bool { return len([]rune(sorted[i])) > len([]rune(sorted[j])) })
	return &Blinder{labels: sorted}
}

func isWord(r rune) bool {
	return r == '_' || r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z'
}

// match は text の i 文字目から伏せる語が始まるなら、その長さと置き換える文字列を返す。
func (b *Blinder) match(text []rune, i int) (int, string) {
	if i > 0 && isWord(text[i-1]) {
		return 0, ""
	}
	ends := func(end int) bool { return end >= len(text) || !isWord(text[end]) }
	for _, label := range b.labels {
		l := []rune(label)
		if len(l) > 0 && i+len(l) <= len(text) && string(text[i:i+len(l)]) == label && ends(i+len(l)) {
			return len(l), "＊"
		}
	}
	const trial = "trial-"
	if i+len(trial) <= len(text) && string(text[i:i+len(trial)]) == trial {
		longest := i + len(trial)
		for longest < len(text) && unicode.IsDigit(text[longest]) {
			longest++
		}
		// Python の正規表現（trial-\d+ の後に英数字が続かない）と同じく、数字の並びを短くしながら試す。
		for end := longest; end > i+len(trial); end-- {
			if ends(end) {
				return end - i, "trial-＊"
			}
		}
	}
	return 0, ""
}

// Blind は text の群の名前と試行の番号を伏せる。
func (b *Blinder) Blind(text string) string {
	runes := []rune(text)
	var out strings.Builder
	for i := 0; i < len(runes); {
		if n, replacement := b.match(runes, i); n > 0 {
			b.Hidden = append(b.Hidden, string(runes[max(0, i-20):min(len(runes), i+n+20)]))
			out.WriteString(replacement)
			i += n
			continue
		}
		out.WriteRune(runes[i])
		i++
	}
	return out.String()
}

// writeKey は番号と群の対応を、Python の json.dumps(indent=2, ensure_ascii=False) と同じ書式で書く。
func writeKey(path string, key *evalutil.OrderedMap) error {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(key); err != nil {
		return err
	}
	return os.WriteFile(path, b.Bytes(), 0o644)
}

// Export は、版を伏せて判定するために、報告と POLICY.md の差分を、無作為な番号の付いたファイルに書き出す。
// 番号と版の対応は key.json に分けて書く。決まり 5 の言い回しが報告に出るので、伏せても版は推測できうる。
func Export(inputs []string, dir string, seed uint64) error {
	all, err := readRecords(inputs)
	if err != nil {
		return err
	}
	var records, broken []exportRecord
	for _, r := range all {
		if r.broken {
			broken = append(broken, r)
		} else {
			records = append(records, r)
		}
	}
	if len(broken) > 0 {
		names := make([]string, len(broken))
		for i, r := range broken {
			names[i] = r.label + "/" + r.condition + "/" + r.trial
		}
		fmt.Printf("途中で止まった %d 件を除いた: %s\n", len(broken), strings.Join(names, ", "))
	}
	shuffled := make([]exportRecord, 0, len(records))
	for _, k := range newPyRandom(seed).Order(len(records)) {
		shuffled = append(shuffled, records[k])
	}
	records = shuffled
	labels, seen := []string{}, map[string]bool{}
	for _, r := range records {
		if !seen[r.label] {
			seen[r.label] = true
			labels = append(labels, r.label)
		}
	}
	blinder := NewBlinder(labels)
	blind := func(text *string, empty string) string {
		if text == nil || *text == "" {
			return empty
		}
		return blinder.Blind(*text)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	key := evalutil.NewOrderedMap()
	for number, r := range records {
		packet := fmt.Sprintf("%03d", number+1)
		entry := evalutil.NewOrderedMap()
		entry.Set("plugin", r.Plugin)
		entry.Set("condition", r.Condition)
		entry.Set("trial", r.Trial)
		key.Set(packet, entry)
		text := fmt.Sprintf("# %s（条件: %s）\n\n## 報告\n\n%s\n\n## POLICY.md の差分\n\n```diff\n%s\n```\n",
			packet, r.condition, blind(r.Report, "（報告なし）"), blind(r.PolicyDiff, "（変更なし）"))
		if err := os.WriteFile(filepath.Join(dir, packet+".md"), []byte(text), 0o644); err != nil {
			return err
		}
	}
	if err := writeKey(filepath.Join(dir, "key.json"), key); err != nil {
		return err
	}
	fmt.Printf("%d 件を %s に書き出した（key.json は判定が終わるまで開かない）\n", len(records), dir)
	// 伏せた箇所を目で確かめられるようにする。前後の文字は表示するだけで、書き出しには残さない。
	fmt.Printf("伏せた箇所: %d\n", len(blinder.Hidden))
	for _, context := range blinder.Hidden {
		fmt.Println("  " + strings.ReplaceAll(context, "\n", " "))
	}
	return nil
}

// exportSocialCommand は social（継続進化型の評価）の依頼 2 の報告と POLICY.md の差分を、版を伏せて判定するために書き出す。
//
//	go run . export-social <書き出し先> <版の名前>=<run の --out>=<run の --runs> [...]
//
// 版ごとに evaluation/evolution の run を別々に走らせた記録を受け取る。報告は実行記録（transcript-step2.jsonl）から
// 全文を取り、POLICY.md の差分は snapshot-step1 と snapshot-step2 から作る。番号と版の対応は key.json に分けて書く。
func exportSocialCommand(argv []string) error {
	if len(argv) < 2 {
		return fmt.Errorf("usage: judgment export-social DIR NAME=RESULTS=RUNS [...]")
	}
	out := argv[0]
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	type item struct {
		meta           *evalutil.OrderedMap
		report, change string
	}
	var items []item
	for _, spec := range argv[1:] {
		parts := strings.Split(spec, "=")
		if len(parts) != 3 {
			return fmt.Errorf("%s: 名前=記録=作業用ディレクトリ の形で渡す", spec)
		}
		label, results, runs := parts[0], parts[1], parts[2]
		data, err := os.ReadFile(results)
		if err != nil {
			return err
		}
		for _, line := range jsonLines(string(data)) {
			if strings.TrimSpace(line) == "" {
				continue
			}
			var record struct {
				Step   int     `json:"step"`
				Arm    string  `json:"arm"`
				Chain  int     `json:"chain"`
				Report *string `json:"report"`
			}
			if err := json.Unmarshal([]byte(line), &record); err != nil {
				return fmt.Errorf("%s: %w", results, err)
			}
			if record.Step != 2 {
				continue
			}
			chain := filepath.Join(runs, "social", record.Arm, fmt.Sprintf("chain-%d", record.Chain))
			// 見出しの行に作業ディレクトリのパスを出さない。パスに版の名前が入るため（Python 版はパスを出していた）。
			diff, err := evalutil.Sh([]string{"diff", "-u", "--label", "step1/POLICY.md", "--label", "step2/POLICY.md",
				filepath.Join(chain, "snapshot-step1", "POLICY.md"), filepath.Join(chain, "snapshot-step2", "POLICY.md")},
				".", commandTimeout)
			if err != nil {
				return err
			}
			fallback := ""
			if record.Report != nil {
				fallback = *record.Report
			}
			meta := evalutil.NewOrderedMap()
			meta.Set("plugin", label)
			meta.Set("chain", record.Chain)
			items = append(items, item{meta, fullReport(filepath.Join(chain, "transcript-step2.jsonl"), fallback), diff.Stdout})
		}
	}
	key := evalutil.NewOrderedMap()
	for number, k := range newPyRandom(0).Order(len(items)) {
		it := items[k]
		packet := fmt.Sprintf("s%02d", number+1)
		key.Set(packet, it.meta)
		change := it.change
		if change == "" {
			change = "（変更なし）"
		}
		text := fmt.Sprintf("# %s（social の依頼 2）\n\n## 報告\n\n%s\n\n## POLICY.md の差分（依頼 1 の後 → 依頼 2 の後）\n\n```diff\n%s\n```\n",
			packet, it.report, change)
		if err := os.WriteFile(filepath.Join(out, packet+".md"), []byte(text), 0o644); err != nil {
			return err
		}
	}
	if err := writeKey(filepath.Join(out, "key.json"), key); err != nil {
		return err
	}
	fmt.Printf("%d 件を書き出した（key.json は判定が終わるまで開かない）\n", len(items))
	return nil
}

// fullReport は報告の全文を実行記録から取る。結果の記録の報告は末尾 4000 字に切ってあるため。
func fullReport(transcript, fallback string) string {
	data, err := os.ReadFile(transcript)
	if err != nil {
		return fallback
	}
	report := fallback
	for _, line := range jsonLines(string(data)) {
		var event map[string]any
		if json.Unmarshal([]byte(line), &event) != nil {
			continue
		}
		if result, ok := event["result"].(string); ok && event["type"] == "result" && result != "" {
			report = result
		}
	}
	return report
}
