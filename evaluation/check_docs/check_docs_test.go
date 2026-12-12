package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestMarkdownLinesSkipsFences(t *testing.T) {
	text := "a\n```sh\nin\n```\nb\n~~~~\nin\n~~~\nstill in\n~~~~~\nc\n    ```\nd\n"
	lines, err := MarkdownLines(text, "x.md")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, l := range lines {
		got = append(got, l.Text)
	}
	if want := "a b c     ``` d"; strings.Join(got, " ") != want {
		t.Errorf("got %q, want %q", strings.Join(got, " "), want)
	}
	if lines[2].Number != 11 {
		t.Errorf("line number %d, want 11", lines[2].Number)
	}
	if _, err := MarkdownLines("```\nopen\n", "x.md"); err == nil || !strings.Contains(err.Error(), "unclosed") {
		t.Errorf("unclosed fence: %v", err)
	}
}

func TestAnchors(t *testing.T) {
	lines, _ := MarkdownLines("# テスト用の見出し\n## Same\n## Same\n## C++ & Go: 比較（2026）\n#NoSpace\n", "x.md")
	anchors := Anchors(lines)
	for _, want := range []string{"テスト用の見出し", "same", "same-1", "c--go-比較2026"} {
		if !anchors[want] {
			t.Errorf("missing anchor %q in %v", want, anchors)
		}
	}
	if len(anchors) != 4 {
		t.Errorf("anchors %v", anchors)
	}
}

func TestSplitURLAndUnquote(t *testing.T) {
	for href, want := range map[string][3]string{
		"a.md#x":          {"false", "a.md", "x"},
		"#x":              {"false", "", "x"},
		"https://e.com/a": {"true", "", ""},
		"mailto:a@b":      {"true", "", ""},
		"//host/a":        {"true", "", ""},
		"a.md?q=1#y":      {"false", "a.md", "y"},
	} {
		external, path, fragment := splitURL(href)
		if got := [3]string{map[bool]string{true: "true", false: "false"}[external], path, fragment}; got != want {
			t.Errorf("splitURL(%q) = %v, want %v", href, got, want)
		}
	}
	for in, want := range map[string]string{"a%20b": "a b", "%E8%A6%8B": "見", "100%": "100%", "%zz": "%zz"} {
		if got := unquote(in); got != want {
			t.Errorf("unquote(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestRepository はこのリポジトリの文書を検査する（CI の検査と同じ）。
func TestRepository(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d:\n%s", code, stderr.String())
	}
	if !strings.HasSuffix(strings.TrimSpace(stdout.String()), "Skills OK") {
		t.Errorf("unexpected output %q", stdout.String())
	}
}
