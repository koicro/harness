// Package study は、段階 1 の例、判断の条件、プロンプト、判断の記録を扱う。
package study

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Verdict は判断の結果である。
type Verdict string

const (
	Adopt  Verdict = "adopt"
	Reject Verdict = "reject"
	Hold   Verdict = "hold"
)

// Valid は v が 3 つの判断のどれかかを返す。
func (v Verdict) Valid() bool { return v == Adopt || v == Reject || v == Hold }

// Case は判断の例である。before と after のコードは cases/<ID>/ に置く。
type Case struct {
	ID               string   `yaml:"id"`
	Seed             string   `yaml:"seed"`
	Set              string   `yaml:"set"`
	Axis             string   `yaml:"axis"`
	Context          string   `yaml:"context"`
	ProposedExpected Verdict  `yaml:"proposed_expected"`
	ProposedReason   string   `yaml:"proposed_reason"`
	OwnerExpected    *Verdict `yaml:"owner_expected"`
	OwnerReason      string   `yaml:"owner_reason"`
	OwnerTags        []string `yaml:"owner_tags"`
}

// Expected は採点に使う期待する判断を返す。持ち主が決めていなければ、案を返し、decided は false である。
func (c Case) Expected() (v Verdict, decided bool) {
	if c.OwnerExpected != nil {
		return *c.OwnerExpected, true
	}
	return c.ProposedExpected, false
}

// LoadCases は cases.yaml を読む。未知の項目があれば、書き間違いとしてエラーにする。
func LoadCases(path string) ([]Case, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cs []Case
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&cs); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	seen := map[string]bool{}
	for _, c := range cs {
		if seen[c.ID] {
			return nil, fmt.Errorf("%s: 例の ID %s が重複している", path, c.ID)
		}
		seen[c.ID] = true
		if !c.ProposedExpected.Valid() || (c.OwnerExpected != nil && !c.OwnerExpected.Valid()) {
			return nil, fmt.Errorf("%s: 例 %s の期待する判断が adopt、reject、hold のどれでもない", path, c.ID)
		}
	}
	return cs, nil
}

// Conditions は判断の条件の名前である。concepts は持ち主が定義した概念だけを、qdl+concepts は qdl に
// その概念を足して渡す。skill は持ち主のプラグインを読み込み、モデルが Skill ツールでスキルを読めるようにする。
// skill+concepts は、それに持ち主が定義した概念を足す。
var Conditions = []string{"none", "prose", "qdl", "concepts", "qdl+concepts", "skill", "skill+concepts"}

// DefaultConditions は、judge が既定で使う条件である。
var DefaultConditions = []string{"none", "skill", "skill+concepts"}

// UsesPlugins は、条件 cond で持ち主のプラグインを読み込むかを返す。
func UsesPlugins(cond string) bool { return cond == "skill" || cond == "skill+concepts" }

// Criteria は条件 cond で渡す基準の文面を defsDir から読む。none なら空を返す。
func Criteria(defsDir, cond string) (string, error) {
	var files []string
	switch cond {
	case "none", "skill":
		return "", nil
	case "prose":
		files = []string{"prose.md"}
	case "qdl", "qdl+concepts":
		files = []string{"qdl.yaml", "examples.md"}
	case "concepts", "skill+concepts":
	default:
		return "", fmt.Errorf("未知の条件 %q", cond)
	}
	var b strings.Builder
	for _, f := range files {
		s, err := os.ReadFile(filepath.Join(defsDir, f))
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "--- %s\n%s\n", f, strings.TrimRight(string(s), "\n"))
	}
	if strings.HasSuffix(cond, "concepts") {
		cs, err := LoadConcepts(filepath.Join(defsDir, "concepts.yaml"))
		if err != nil {
			return "", err
		}
		b.WriteString("--- concepts\n" + RenderConcepts(cs) + "\n")
	}
	return b.String(), nil
}

// Concept は持ち主が定義した品質の概念である。例と反例は、判断させる例そのものを参照し、
// 持ち主の判定を含むので、モデルには渡さない。
type Concept struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	Definition  string `yaml:"definition"`
	AppliesWhen string `yaml:"applies_when"`
}

// LoadConcepts は concepts.yaml から、モデルに渡す項目だけを読む。定義が空の概念があればエラーにする。
func LoadConcepts(path string) ([]Concept, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cs []Concept
	if err := yaml.Unmarshal(b, &cs); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for _, c := range cs {
		if strings.TrimSpace(c.Definition) == "" {
			return nil, fmt.Errorf("%s: 概念 %s の定義が空である", path, c.ID)
		}
	}
	return cs, nil
}

// RenderConcepts は概念を、名前、定義、適用する場面の順に書く。
func RenderConcepts(cs []Concept) string {
	var b strings.Builder
	for i, c := range cs {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "## %s(%s)\n\n定義:\n%s\n", c.Name, c.ID, strings.TrimRight(c.Definition, "\n"))
		if a := strings.TrimSpace(c.AppliesWhen); a != "" {
			fmt.Fprintf(&b, "\n適用する場面:\n%s\n", strings.TrimRight(c.AppliesWhen, "\n"))
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// readSide は cases/<id>/<side>/ の Go のファイルを、名前の順に連結して返す。
func readSide(dir string) (string, error) {
	var names []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
			names = append(names, p)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if len(names) == 0 {
		return "", fmt.Errorf("%s に Go のファイルがない", dir)
	}
	sort.Strings(names)
	var b strings.Builder
	for _, n := range names {
		s, err := os.ReadFile(n)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "// file: %s\n%s\n", filepath.Base(n), strings.TrimRight(string(s), "\n"))
	}
	return b.String(), nil
}

// Prompt は、例 c を条件 criteria(空なら基準なし)で判断させるプロンプトを作る。
func Prompt(casesDir string, c Case, criteria string) (string, error) {
	before, err := readSide(filepath.Join(casesDir, c.ID, "before"))
	if err != nil {
		return "", err
	}
	after, err := readSide(filepath.Join(casesDir, c.ID, "after"))
	if err != nil {
		return "", err
	}
	ctx := strings.TrimRight(c.Context, "\n")
	if ctx == "" {
		ctx = "(なし)"
	}
	var b strings.Builder
	b.WriteString("Go のコードの変更を採るかを判断してください。変更前と変更後の公開の振る舞いは同じで、テストで確かめてあります。\n\n")
	if criteria != "" {
		b.WriteString("## 判断の基準\n\n" + criteria + "\n\n")
	}
	b.WriteString("## 変更の文脈\n\n" + ctx + "\n\n")
	b.WriteString("## 変更前\n\n```go\n" + before + "```\n\n")
	b.WriteString("## 変更後\n\n```go\n" + after + "```\n\n")
	b.WriteString("verdict には、変更を採るなら adopt、採らないなら reject、判断に必要な情報がないなら hold を書き、reason に理由を書いてください。")
	return b.String(), nil
}

// ResponseSchema は判断の応答の JSON Schema である。
const ResponseSchema = `{"type":"object","properties":{"verdict":{"type":"string","enum":["adopt","reject","hold"]},"reason":{"type":"string"}},"required":["verdict","reason"],"additionalProperties":false}`

// Result は 1 回の判断の記録である。
type Result struct {
	Case       string  `json:"case"`
	Condition  string  `json:"condition"`
	Model      string  `json:"model"`
	Trial      int     `json:"trial"`
	Verdict    Verdict `json:"verdict,omitempty"`
	Reason     string  `json:"reason,omitempty"`
	Error      string  `json:"error,omitempty"`
	InputTok   int     `json:"input_tokens"`
	OutputTok  int     `json:"output_tokens"`
	DurationMS int64   `json:"duration_ms"`
	At         string  `json:"at"`
	// Loaded は、判断した環境が起動時に読み込んだものである。SkillsUsed は、判断の途中でモデルが読んだスキルである。
	// PluginHash は、読み込ませたプラグインのファイルの中身から作った値で、スキルの版を見分ける。
	Loaded     *Loaded  `json:"loaded,omitempty"`
	SkillsUsed []string `json:"skills_used,omitempty"`
	PluginHash string   `json:"plugin_hash,omitempty"`
}

// Loaded は、Claude Code が起動時に読み込んだものの一覧である。
type Loaded struct {
	CLIVersion string   `json:"cli_version,omitempty"`
	Tools      []string `json:"tools"`
	Plugins    []string `json:"plugins"`
	Skills     []string `json:"skills"`
	Agents     []string `json:"agents"`
	MCPServers []string `json:"mcp_servers"`
}

// Key は再開のときに同じ試行を見分ける。
func (r Result) Key() string { return Key(r.Case, r.Condition, r.Model, r.Trial) }

// Key は例、条件、モデル、試行の番号から試行の識別子を作る。
func Key(caseID, cond, model string, trial int) string {
	return fmt.Sprintf("%s|%s|%s|%d", caseID, cond, model, trial)
}

// LoadResults は記録のファイルを読む。ファイルがなければ空を返す。
func LoadResults(path string) ([]Result, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var rs []Result
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for line := 1; sc.Scan(); line++ {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var r Result
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, line, err)
		}
		rs = append(rs, r)
	}
	return rs, sc.Err()
}

// Done は、エラーなく終わった試行の識別子の集合を返す。エラーの試行は、再開のときにやり直す。
func Done(rs []Result) map[string]bool {
	done := map[string]bool{}
	for _, r := range rs {
		if r.Error == "" {
			done[r.Key()] = true
		}
	}
	return done
}
