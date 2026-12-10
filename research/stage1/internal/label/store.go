// Package label は、cases.yaml の例を読み、持ち主の判断(owner_expected、owner_reason、owner_tags)を書き戻す。
//
// 読み込みは寛容にする。例は id を持つ写像でありさえすればよく、ほかの項目は名前を問わず表示のために返す。
// 書き戻しでは、判断を変えた例の部分だけを書き直し、ファイルのほかの部分(注釈、空行、ほかの例)は 1 バイトも変えない。
package label

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

// 持ち主の判断を書く項目の名前。この順に並べる。
const (
	KeyExpected = "owner_expected"
	KeyReason   = "owner_reason"
	KeyTags     = "owner_tags"
)

var ownerKeys = []string{KeyExpected, KeyReason, KeyTags}

// Verdicts は判断に使える値である。
var Verdicts = []string{"adopt", "reject", "hold"}

// Label は持ち主の判断である。空の値は、その項目を書かないことを表す。
type Label struct {
	Expected string   `json:"expected"`
	Reason   string   `json:"reason"`
	Tags     []string `json:"tags"`
}

// Field は、持ち主の判断以外の項目である。値が写像や列なら YAML の文面で返す。
type Field struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Item は 1 つの例である。
type Item struct {
	ID     string  `json:"id"`
	Fields []Field `json:"fields"`
	Owner  Label   `json:"owner"`
}

// Load は path の例を読む。
func Load(path string) ([]Item, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	_, seq, err := parse(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	items := make([]Item, 0, len(seq.Content))
	seen := map[string]bool{}
	for i, n := range seq.Content {
		it, err := toItem(n)
		if err != nil {
			return nil, fmt.Errorf("%s: %d 番目の例: %w", path, i+1, err)
		}
		if seen[it.ID] {
			return nil, fmt.Errorf("%s: 例の ID %s が重複している", path, it.ID)
		}
		seen[it.ID] = true
		items = append(items, it)
	}
	return items, nil
}

func parse(b []byte) (*yaml.Node, *yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, nil, err
	}
	if doc.Kind == 0 {
		return &doc, &yaml.Node{Kind: yaml.SequenceNode}, nil
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.SequenceNode {
		return nil, nil, errors.New("最上位が例の列ではない")
	}
	return &doc, doc.Content[0], nil
}

func toItem(n *yaml.Node) (Item, error) {
	if n.Kind != yaml.MappingNode {
		return Item{}, errors.New("写像ではない")
	}
	var it Item
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i].Value, n.Content[i+1]
		switch k {
		case "id":
			it.ID = v.Value
		case KeyExpected:
			it.Owner.Expected = v.Value
		case KeyReason:
			it.Owner.Reason = v.Value
		case KeyTags:
			if v.Kind == yaml.SequenceNode {
				for _, t := range v.Content {
					it.Owner.Tags = append(it.Owner.Tags, t.Value)
				}
			} else if v.Value != "" {
				it.Owner.Tags = []string{v.Value}
			}
		default:
			it.Fields = append(it.Fields, Field{Key: k, Value: render(v)})
		}
	}
	if it.ID == "" {
		return Item{}, errors.New("id がない")
	}
	return it, nil
}

func render(v *yaml.Node) string {
	if v.Kind == yaml.ScalarNode {
		return v.Value
	}
	b, err := yaml.Marshal(v)
	if err != nil {
		return ""
	}
	return strings.TrimRight(string(b), "\n")
}

// Normalize は判断を書く形にそろえる。理由の前後の空白と、空のタグ、重複するタグを除く。
func (l Label) Normalize() (Label, error) {
	l.Expected = strings.TrimSpace(l.Expected)
	if l.Expected != "" && !valid(l.Expected) {
		return l, fmt.Errorf("判断 %q は %s のどれでもない", l.Expected, strings.Join(Verdicts, "、"))
	}
	l.Reason = strings.TrimSpace(strings.ReplaceAll(l.Reason, "\r\n", "\n"))
	var tags []string
	seen := map[string]bool{}
	for _, t := range l.Tags {
		t = strings.TrimSpace(t)
		if t != "" && !seen[t] {
			seen[t] = true
			tags = append(tags, t)
		}
	}
	l.Tags = tags
	return l, nil
}

func valid(v string) bool {
	for _, x := range Verdicts {
		if v == x {
			return true
		}
	}
	return false
}

// Save は、例 id の持ち主の判断を l にして path に書き戻す。書く直前にファイルを読み直すので、
// ほかの道具やエディタがファイルを変えていても、その変更を消さない。
func Save(path, id string, l Label) error {
	l, err := l.Normalize()
	if err != nil {
		return err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	out, err := Apply(b, id, l)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if bytes.Equal(out, b) {
		return nil
	}
	return writeAtomic(path, out)
}

// Apply は、src の例 id の持ち主の判断を l にした文面を返す。例 id の行だけを書き直す。
func Apply(src []byte, id string, l Label) ([]byte, error) {
	_, seq, err := parse(src)
	if err != nil {
		return nil, err
	}
	idx := -1
	for i, n := range seq.Content {
		if it, err := toItem(n); err == nil && it.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, fmt.Errorf("例 %s がない", id)
	}
	item := seq.Content[idx]
	if item.Style&yaml.FlowStyle != 0 {
		return nil, fmt.Errorf("例 %s は 1 行の形で書かれていて、書き戻せない", id)
	}
	setOwner(item, l)

	lines := strings.SplitAfter(string(src), "\n")
	start := item.Line - 1
	end := len(lines)
	if idx+1 < len(seq.Content) {
		end = seq.Content[idx+1].Line - 1
	}
	// 例の範囲の末尾にある空行と、行頭から始まる注釈は、次の例のものとして残す
	for end > start+1 {
		s := strings.TrimSpace(lines[end-1])
		if s == "" || strings.HasPrefix(lines[end-1], "#") {
			end--
			continue
		}
		break
	}
	// 例の前の注釈は、最初の行より前にあるので範囲に入らない。二重に書かないように外す
	head := item.HeadComment
	item.HeadComment = ""
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{item}}); err != nil {
		return nil, err
	}
	enc.Close()
	item.HeadComment = head

	var out strings.Builder
	for _, s := range lines[:start] {
		out.WriteString(s)
	}
	out.Write(buf.Bytes())
	for _, s := range lines[end:] {
		out.WriteString(s)
	}
	return []byte(out.String()), nil
}

// setOwner は写像 m の持ち主の判断を l にする。項目は、最初の持ち主の項目があった位置、なければ末尾に置く。
func setOwner(m *yaml.Node, l Label) {
	pos := -1
	var rest []*yaml.Node
	for i := 0; i+1 < len(m.Content); i += 2 {
		if isOwnerKey(m.Content[i].Value) {
			if pos < 0 {
				pos = len(rest)
			}
			continue
		}
		rest = append(rest, m.Content[i], m.Content[i+1])
	}
	if pos < 0 {
		pos = len(rest)
	}
	var owner []*yaml.Node
	str := func(s string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s} }
	if l.Expected != "" {
		owner = append(owner, str(KeyExpected), str(l.Expected))
	}
	if l.Reason != "" {
		v := str(l.Reason)
		if strings.Contains(l.Reason, "\n") {
			v.Style = yaml.LiteralStyle
		}
		owner = append(owner, str(KeyReason), v)
	}
	if len(l.Tags) > 0 {
		seq := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Style: yaml.FlowStyle}
		for _, t := range l.Tags {
			seq.Content = append(seq.Content, str(t))
		}
		owner = append(owner, str(KeyTags), seq)
	}
	content := append([]*yaml.Node{}, rest[:pos]...)
	content = append(content, owner...)
	content = append(content, rest[pos:]...)
	m.Content = content
}

func isOwnerKey(k string) bool {
	for _, x := range ownerKeys {
		if k == x {
			return true
		}
	}
	return false
}

func writeAtomic(path string, b []byte) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".label-*.yaml")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp, info.Mode().Perm()); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
