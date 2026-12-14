package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/koicro/harness/evaluation/internal/skills"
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

// 配布ディレクトリを一時リポジトリに複製し、リンク先が存在する場合の同期不良も検出する。
func TestPluginDrift(t *testing.T) {
	root := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	if err := os.CopyFS(filepath.Join(root, "plugin"), os.DirFS(filepath.Join(defaultRoot(), "plugin"))); err != nil {
		t.Fatal(err)
	}
	write := func(name, s string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(s), 0644); err != nil {
			t.Fatal(err)
		}
	}
	var cases string
	for _, skill := range skills.References {
		cases += skill.Skill + "\t" + skill.Skill + "\n"
		write("evaluation/ablation/tasks/"+skill.Skill+"/task.json", `{"skill":"`+skill.Skill+`"}`)
	}
	cases += "no skill\t(none)\n"
	const routing = "evaluation/skill_routing/routing_cases.tsv"
	write(routing, cases)
	if problems, _, err := Check(root); err != nil || len(problems) > 0 {
		t.Fatalf("before: %v %v", problems, err)
	}
	write("plugin/plugin.json", `{"version":"broken"}`)
	write("plugin/hooks/verification-rules.md", "5. drift\n")
	write("plugin/skills/debugging/SKILL.md", "---\nname: wrong\n---\n")
	write("plugin/skills/spec-reconstruction/SKILL.md", "---\nname: spec-reconstruction\n---\n")
	write(routing, cases+"debugging\tunknown\n")
	problems, _, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"versions differ", "COMMON_RULES.md", "front matter name", "unreachable DIFF.md", "duplicate prompt", "unknown={'unknown'}"} {
		if !strings.Contains(strings.Join(problems, "\n"), want) {
			t.Errorf("missing %q in %v", want, problems)
		}
	}
}
