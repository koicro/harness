package evalutil

import (
	"encoding/json"
	"testing"
)

func TestPySeparators(t *testing.T) {
	got := string(PySeparators([]byte(`{"a":[1,2],"b":"x, y: \"z\",:","c":{"d":null}}`)))
	want := `{"a": [1, 2], "b": "x, y: \"z\",:", "c": {"d": null}}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestOrderedMapRoundTrip(t *testing.T) {
	line := `{"task": "ledger", "pass": true, "checks": [{"name": "a", "pass": false}], "cost_usd": 0.21893, "report": "<判定>"}`
	var m OrderedMap
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatal(err)
	}
	encoded, err := Encode(&m)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != line {
		t.Errorf("round trip changed the line:\n%s\n%s", encoded, line)
	}
	m.Set("pass", false)
	m.Set("regraded", true)
	encoded, _ = Encode(&m)
	want := `{"task": "ledger", "pass": false, "checks": [{"name": "a", "pass": false}], "cost_usd": 0.21893, "report": "<判定>", "regraded": true}`
	if string(encoded) != want {
		t.Errorf("got %s", encoded)
	}
}

func TestSplitLines(t *testing.T) {
	cases := map[string][]string{
		"": nil, "a": {"a"}, "a\n": {"a"}, "a\nb": {"a", "b"}, "a\r\nb\r\n": {"a", "b"},
		"\n\n": {"", ""}, "a\rb": {"a", "b"}, "a b": {"a", "b"},
	}
	for text, want := range cases {
		got := SplitLines(text)
		if len(got) != len(want) {
			t.Errorf("SplitLines(%q) = %q, want %q", text, got, want)
			continue
		}
		for i := range got {
			if got[i] != want[i] {
				t.Errorf("SplitLines(%q) = %q, want %q", text, got, want)
			}
		}
	}
}
