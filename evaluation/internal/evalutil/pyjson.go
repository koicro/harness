package evalutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// 結果の JSONL は、Python 版の json.dumps(record, ensure_ascii=False) と同じ書式で書く。
// キーは書き込んだ順に並べ、区切りは ", " と ": " にする。

// Encode は v を Python の json.dumps と同じ区切りの JSON にする。
func Encode(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, bytes.TrimRight(b.Bytes(), "\n")); err != nil {
		return nil, err
	}
	return PySeparators(compact.Bytes()), nil
}

// PySeparators は詰めて書いた JSON の区切りを、Python の json.dumps と同じ ", " と ": " にする。
func PySeparators(compact []byte) []byte {
	var out bytes.Buffer
	inString, escaped := false, false
	for _, c := range compact {
		out.WriteByte(c)
		switch {
		case escaped:
			escaped = false
		case inString && c == '\\':
			escaped = true
		case c == '"':
			inString = !inString
		case !inString && (c == ',' || c == ':'):
			out.WriteByte(' ')
		}
	}
	return out.Bytes()
}

// JSONString は文字列を JSON の文字列にする（HTML の文字はエスケープしない）。
func JSONString(s string) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.Encode(s)
	return strings.TrimRight(b.String(), "\n")
}

// OrderedMap はキーを最初に入れた順に保つ JSON のオブジェクト（Python の dict に当たる）。
// 読み込んだ値は json.RawMessage のまま持ち、書き出すときに元の内容を変えない。
type OrderedMap struct {
	keys   []string
	values map[string]any
}

// NewOrderedMap は空の OrderedMap を作る。
func NewOrderedMap() *OrderedMap { return &OrderedMap{values: map[string]any{}} }

// Set は値を入れる。既にあるキーは位置を変えずに値だけを替える。
func (m *OrderedMap) Set(key string, value any) {
	if m.values == nil {
		m.values = map[string]any{}
	}
	if _, ok := m.values[key]; !ok {
		m.keys = append(m.keys, key)
	}
	m.values[key] = value
}

// Get は値を返す。
func (m *OrderedMap) Get(key string) (any, bool) {
	v, ok := m.values[key]
	return v, ok
}

// Has はキーがあるかを返す。
func (m *OrderedMap) Has(key string) bool {
	_, ok := m.values[key]
	return ok
}

// Keys はキーを順に返す。
func (m *OrderedMap) Keys() []string { return append([]string(nil), m.keys...) }

// Update は other のキーを順に入れる（Python の dict.update）。
func (m *OrderedMap) Update(other *OrderedMap) {
	for _, k := range other.keys {
		m.Set(k, other.values[k])
	}
}

// Decode はキーの値を v に読み込む。
func (m *OrderedMap) Decode(key string, v any) error {
	value, ok := m.values[key]
	if !ok {
		return fmt.Errorf("no key %q", key)
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// MarshalJSON はキーを順に書き出す。
func (m *OrderedMap) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range m.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(JSONString(k))
		b.WriteByte(':')
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(m.values[k]); err != nil {
			return nil, err
		}
		b.Truncate(b.Len() - 1)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// UnmarshalJSON はキーの順を保って読み込む。値は json.RawMessage のまま持つ。
func (m *OrderedMap) UnmarshalJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	token, err := dec.Token()
	if err != nil {
		return err
	}
	if token != json.Delim('{') {
		return fmt.Errorf("expected an object")
	}
	*m = OrderedMap{values: map[string]any{}}
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return err
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return err
		}
		m.Set(token.(string), raw)
	}
	_, err = dec.Token()
	return err
}

// PyBool は Python の str(bool) と同じ True／False を返す。
func PyBool(b bool) string {
	if b {
		return "True"
	}
	return "False"
}

// PyList は文字列のリストを Python の str(list) と同じ書式にする。
func PyList(items []string) string {
	quoted := make([]string, len(items))
	for i, s := range items {
		quoted[i] = "'" + s + "'"
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

// Tail は末尾の n バイトを返す。
func Tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}

// TailRunes は末尾の n 文字を返す（Python の s[-n:]）。
func TailRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[len(r)-n:])
}

// Truthy は JSON の値を Python の bool() と同じ規則で真偽にする。
func Truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case float64:
		return x != 0
	case int:
		return x != 0
	case string:
		return x != ""
	case []any:
		return len(x) > 0
	case map[string]any:
		return len(x) > 0
	case json.RawMessage:
		var decoded any
		if json.Unmarshal(x, &decoded) != nil {
			return false
		}
		return Truthy(decoded)
	}
	return true
}

// SplitLines は Python の str.splitlines() と同じく、行の区切り（\n、\r\n、\r など）で分け、区切りは含めない。
func SplitLines(text string) []string {
	var lines []string
	runes := []rune(text)
	var current []rune
	for i := 0; i < len(runes); i++ {
		switch runes[i] {
		case '\r':
			if i+1 < len(runes) && runes[i+1] == '\n' {
				i++
			}
			lines = append(lines, string(current))
			current = current[:0]
		case '\n', '\v', '\f', '\x1c', '\x1d', '\x1e', '\u0085', ' ', ' ':
			lines = append(lines, string(current))
			current = current[:0]
		default:
			current = append(current, runes[i])
		}
	}
	if len(current) > 0 {
		lines = append(lines, string(current))
	}
	return lines
}
