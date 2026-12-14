package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// useTasks は課題の置き場を一時的に差し替える。
func useTasks(t *testing.T, dir string) {
	t.Helper()
	saved := Tasks
	Tasks = dir
	t.Cleanup(func() { Tasks = saved })
}

func TestSelftestGoTask(t *testing.T) {
	useTasks(t, filepath.Join("testdata", "tasks"))
	var out bytes.Buffer
	if failures := Selftest(&out); failures != 0 {
		t.Fatalf("selftest failures %d:\n%s", failures, out.String())
	}
	for _, want := range []string{
		"visible=pass(expected pass)",
		"hidden_tests:before=False(expected False)",
		"regression_test:before=False(expected False)",
		"go_only:before=True(expected True)",
		"with-python=False(expected False)",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("selftest output lacks %q:\n%s", want, out.String())
		}
	}
}

func writeTask(t *testing.T, root, name, taskJSON string, files map[string]string) {
	t.Helper()
	dir := filepath.Join(root, name)
	files["task.json"] = taskJSON
	for path, content := range files {
		full := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestValidateRequiresGoForNewTasks(t *testing.T) {
	root := t.TempDir()
	useTasks(t, root)
	goMod := "module example.com/x\n\ngo 1.22\n"
	cases := []struct {
		name, taskJSON string
		files          map[string]string
		wantErr        string
	}{
		{"py-new", `{"skill": "debugging", "prompt": "p", "checks": []}`,
			map[string]string{"workspace/a.py": "x = 1\n"}, "Go で書き"},
		{"no-go-mod", `{"skill": "debugging", "language": "go", "prompt": "p", "checks": []}`,
			map[string]string{"workspace/a.go": "package a\n"}, "go.mod"},
		{"mixed", `{"skill": "debugging", "language": "go", "prompt": "p", "checks": []}`,
			map[string]string{"workspace/go.mod": goMod, "workspace/tool.py": ""}, "Go 以外のソース"},
		{"hidden-not-test", `{"skill": "debugging", "language": "go", "prompt": "p", "checks": [{"type": "hidden_tests"}]}`,
			map[string]string{"workspace/go.mod": goMod, "hidden/x/helper.go": "package x\n"}, "*_test.go"},
		{"module", `{"skill": "debugging", "language": "go", "prompt": "p", "checks": [{"type": "hidden_tests", "module": "m"}]}`,
			map[string]string{"workspace/go.mod": goMod}, "module"},
		{"changed-only-no-allowed", `{"skill": "debugging", "language": "go", "prompt": "p", "checks": [{"type": "changed_only"}]}`,
			map[string]string{"workspace/go.mod": goMod}, "allowed"},
		{"bad-visible", `{"skill": "debugging", "language": "go", "visible": "sometimes", "prompt": "p", "checks": []}`,
			map[string]string{"workspace/go.mod": goMod}, "visible"},
		{"ok", `{"skill": "debugging", "language": "go", "prompt": "p", "checks": [{"type": "no_tracked_changes"}]}`,
			map[string]string{"workspace/go.mod": goMod, "workspace/a.go": "package a\n"}, ""},
	}
	for _, c := range cases {
		writeTask(t, root, c.name, c.taskJSON, c.files)
		err := Validate(c.name)
		if c.wantErr == "" {
			if err != nil {
				t.Errorf("%s: unexpected error %v", c.name, err)
			}
		} else if err == nil || !strings.Contains(err.Error(), c.wantErr) {
			t.Errorf("%s: error %v, want containing %q", c.name, err, c.wantErr)
		}
	}
}

func TestExistingTasksStayValid(t *testing.T) {
	tasks, err := ListTasks()
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range tasks {
		if err := Validate(task); err != nil {
			t.Errorf("%s: %v", task, err)
		}
	}
}

func TestAgentToolsByLanguage(t *testing.T) {
	goTools := AgentTools("go")
	if strings.Contains(goTools, "python") || !strings.Contains(goTools, "Bash(go:*)") {
		t.Errorf("go tools: %s", goTools)
	}
	pyTools := AgentTools("python")
	if strings.Contains(pyTools, "Bash(go:*)") || !strings.Contains(pyTools, "Bash(python3:*)") {
		t.Errorf("python tools: %s", pyTools)
	}
}

func TestParseTranscript(t *testing.T) {
	lines := []string{
		`{"type": "system", "subtype": "init", "model": "m1"}`,
		`not json`,
		`{"type": "assistant", "message": {"content": [{"type": "tool_use", "name": "Skill", "input": {"skill": "engineering-harness:debugging"}}, {"type": "tool_use", "name": "Agent", "input": {}}]}}`,
		`{"type": "result", "result": "判定：合格", "subtype": "success", "num_turns": 3, "total_cost_usd": 0.5, "duration_ms": 2500}`,
	}
	info := ParseTranscript(lines)
	if *info.Model != "m1" || info.Skills[0] != "debugging" || info.Agents[0] != "?" ||
		*info.Report != "判定：合格" || info.DurationS != 2 || !info.HasResult {
		t.Errorf("unexpected %+v", info)
	}
}

func TestParseJudge(t *testing.T) {
	stdout := `{"result": "前置き {\"items\": {\"a\": {\"pass\": true, \"quote\": \"q\"}, \"b\": {\"pass\": false}}} 後書き"}`
	got := ParseJudge(stdout, []string{"a", "b"})
	if !got[0].Pass || got[0].Detail != "q" || got[1].Pass {
		t.Errorf("unexpected %+v", got)
	}
	for _, r := range ParseJudge(`{"result": "no json"}`, []string{"a"}) {
		if r.Pass || !strings.HasPrefix(r.Detail, "judge error") {
			t.Errorf("unexpected %+v", r)
		}
	}
}

func TestJudgePromptShape(t *testing.T) {
	prompt := JudgePrompt(Task{Prompt: "課題"}, "基準", []string{"cause", "evidence"}, "報告")
	want := `{"items": {"cause": {"pass": true, "quote": "..."}, "evidence": {"pass": true, "quote": "..."}}}`
	if !strings.HasSuffix(prompt, want) || !strings.Contains(prompt, "<report>\n報告\n</report>") {
		t.Errorf("unexpected prompt:\n%s", prompt)
	}
}

// TestRunWithStubAgent は、偽の claude を使って run の流れ（用意、実行、採点、記録）を確かめる。
// 偽のエージェントは参照解を写したうえで、Go 以外のソースも1つ足す。
func TestRunWithStubAgent(t *testing.T) {
	tasks, err := filepath.Abs(filepath.Join("testdata", "tasks"))
	if err != nil {
		t.Fatal(err)
	}
	useTasks(t, tasks)
	bin := t.TempDir()
	stub := "#!/bin/sh\n" +
		"cp -R " + filepath.Join(tasks, "go-clamp", "reference") + "/. .\n" +
		"echo 'print(1)' > helper.py\n" +
		"for a in \"$@\"; do case \"$a\" in *python*) echo \"python allowed: $a\" >&2; exit 3;; esac; done\n" +
		`echo '{"type": "system", "subtype": "init", "model": "stub"}'` + "\n" +
		`echo '{"type": "result", "result": "直しました", "subtype": "success", "num_turns": 1, "total_cost_usd": 0, "duration_ms": 10}'` + "\n"
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	out := filepath.Join(t.TempDir(), "results.jsonl")
	err = runCommand([]string{"--variants", t.TempDir(), "--arms", "none", "--tasks", "go-clamp",
		"--out", out, "--runs", t.TempDir(), "--parallel", "1"})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	line := string(data)
	for _, want := range []string{
		`"task": "go-clamp"`, `"language": "go"`, `"model": "stub"`, `"report": "直しました"`,
		`{"name": "hidden_tests", "pass": true`, `{"name": "regression_test", "pass": true`,
		`{"name": "go_only", "pass": false, "detail": "helper.py"}`, `"pass": false}`,
	} {
		if !strings.Contains(line, want) {
			t.Errorf("record lacks %s:\n%s", want, line)
		}
	}
}

// 課題が用意した内容と違うファイルが allowed の外にあれば不合格にする。
func TestChangedOnly(t *testing.T) {
	root := t.TempDir()
	useTasks(t, root)
	writeTask(t, root, "scope", `{"skill": "debugging", "language": "go", "prompt": "p",
		"checks": [{"type": "changed_only", "allowed": ["pkg/a.go", "pkg/*_test.go"]}]}`,
		map[string]string{
			"workspace/go.mod":   "module example.com/x\n\ngo 1.22\n",
			"workspace/pkg/a.go": "package pkg\n",
			"workspace/pkg/b.go": "package pkg\n\nvar B = 1\n",
		})
	task := mustLoad("scope")
	for _, c := range []struct {
		name   string
		write  map[string]string
		remove string
		pass   bool
		detail string
	}{
		{"untouched", nil, "", true, ""},
		{"allowed file and new test", map[string]string{"pkg/a.go": "package pkg\n\nvar A = 1\n", "pkg/a_test.go": "package pkg\n"}, "", true, ""},
		{"other file", map[string]string{"pkg/b.go": "package pkg\n\nvar B = 2\n"}, "", false, "pkg/b.go"},
		{"new file outside", map[string]string{"notes.md": "memo\n"}, "", false, "notes.md"},
		{"removed file", nil, "pkg/b.go", false, "pkg/b.go"},
	} {
		t.Run(c.name, func(t *testing.T) {
			workspace := filepath.Join(t.TempDir(), "ws")
			Prepare("scope", workspace)
			for rel, content := range c.write {
				if err := os.WriteFile(filepath.Join(workspace, rel), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if c.remove != "" {
				if err := os.Remove(filepath.Join(workspace, c.remove)); err != nil {
					t.Fatal(err)
				}
			}
			got := checkChangedOnly("scope", task, task.Checks[0], workspace, "")[0]
			if got.Pass != c.pass || got.Detail != c.detail {
				t.Errorf("pass=%v detail=%q, want pass=%v detail=%q", got.Pass, got.Detail, c.pass, c.detail)
			}
		})
	}
}
