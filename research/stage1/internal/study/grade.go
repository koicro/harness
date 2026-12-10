package study

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// Match は、モデルの判断の理由が持ち主の理由と同じ根拠を挙げているかの評価である。
type Match string

const (
	Same      Match = "same"
	Partial   Match = "partial"
	Different Match = "different"
)

// Valid は m が 3 つの評価のどれかかを返す。
func (m Match) Valid() bool { return m == Same || m == Partial || m == Different }

// GradeSchema は理由の評価の応答の JSON Schema である。
const GradeSchema = `{"type":"object","properties":{"verdict":{"type":"string","enum":["same","partial","different"]},"reason":{"type":"string"}},"required":["verdict","reason"],"additionalProperties":false}`

// GradePrompt は、持ち主の理由とモデルの理由を比べさせるプロンプトを作る。判断の結果そのものは渡さず、
// 理由の根拠だけを比べさせる。
func GradePrompt(ownerReason, modelReason string) string {
	var b strings.Builder
	b.WriteString("コードの変更を採るかの判断について、2 つの理由を比べてください。理由の結論(採る、採らない)ではなく、判断の根拠として挙げている性質が同じかを比べます。\n\n")
	b.WriteString("## 理由 A\n\n" + strings.TrimSpace(ownerReason) + "\n\n")
	b.WriteString("## 理由 B\n\n" + strings.TrimSpace(modelReason) + "\n\n")
	b.WriteString("verdict には、B が A と同じ根拠を挙げていれば same、A の根拠の一部だけを挙げているか、A の根拠に加えて別の根拠を主に挙げていれば partial、A の根拠を挙げていなければ different を書き、reason にその理由を書いてください。")
	return b.String()
}

// Grade は 1 つの判断の理由の評価の記録である。Judgment は評価した判断の Key である。
type Grade struct {
	Judgment string `json:"judgment"`
	Grader   string `json:"grader"`
	Match    Match  `json:"match,omitempty"`
	Reason   string `json:"reason,omitempty"`
	Error    string `json:"error,omitempty"`
	At       string `json:"at"`
}

// Key は再開のときに同じ評価を見分ける。
func (g Grade) Key() string { return g.Judgment + "|" + g.Grader }

// LoadGrades は理由の評価の記録を読む。ファイルがなければ空を返す。
func LoadGrades(path string) ([]Grade, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var gs []Grade
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for line := 1; sc.Scan(); line++ {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var g Grade
		if err := json.Unmarshal(sc.Bytes(), &g); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, line, err)
		}
		gs = append(gs, g)
	}
	return gs, sc.Err()
}
