package routing

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// 実際の run.sh を1件だけ実行し、期待する Skill、Claude の出力、終了状態を独立に変える。
func TestRouting(t *testing.T) {
	dir := t.TempDir()
	script, err := os.ReadFile("run.sh")
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"run.sh": string(script),
		"claude": `#!/bin/sh
if [ "$1" = --version ]; then echo mock; exit 0; fi
echo '{"type":"system","subtype":"init","model":"mock"}'
printf '%s\n' "$EVENT"
echo "$DIAG" >&2
exit "$STATUS"
`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0755); err != nil {
			t.Fatal(err)
		}
	}
	skill := `{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Skill","input":{"skill":"engineering-harness:debugging"}}]}}`
	for _, tc := range []struct {
		name, expected, event, status, diag string
		exit                                int
		want                                string
	}{
		{"exact", "debugging", skill, "0", "", 0, "engineering-harness:debugging"},
		{"foreign", "debugging", strings.Replace(skill, "engineering-harness", "another", 1), "0", "", 1, "another:debugging"},
		{"none", "debugging", `{"type":"result","subtype":"success"}`, "0", "", 1, "(none)"},
		{"first-only", "debugging", strings.Replace(skill, "engineering-harness", "another", 1) + "\n" + skill, "0", "", 1, "another:debugging"},
		{"result error", "debugging", skill + "\n" + `{"type":"result","subtype":"error_during_execution","is_error":true}`, "0", "", 2, "cli_error"},
		{"max turns", "debugging", skill + "\n" + `{"type":"result","subtype":"error_max_turns","is_error":true}`, "1", "", 0, "| engineering-harness:debugging | 1 | ok |"},
		{"max turns without skill", "debugging", `{"type":"result","subtype":"error_max_turns","is_error":true}`, "1", "", 1, "| (none) | 1 | mismatch |"},
		{"failed", "debugging", skill, "1", "", 2, "cli_error"},
		{"timeout", "debugging", skill, "124", "", 2, "timeout"},
		{"auth", "debugging", "", "1", "Invalid API key", 2, "auth_error"},
		{"invalid", "debugging", skill + "\nbroken", "0", "", 2, "parse_error"},
		{"empty", "debugging", "", "0", "", 2, "parse_error"},
		{"none expected", "(none)", `{"type":"result","subtype":"success"}`, "0", "", 0, "| (none) | (none) | 0 | ok |"},
		{"none expected, foreign", "(none)", strings.Replace(skill, "engineering-harness", "another", 1), "0", "", 0, "| (none) | another:debugging | 0 | ok |"},
		{"none expected but invoked", "(none)", skill, "0", "", 1, "| (none) | engineering-harness:debugging | 0 | mismatch |"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(dir, "routing_cases.tsv"), []byte("調査のみ\t"+tc.expected+"\n"), 0644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", filepath.Join(dir, "run.sh"), "../../plugin")
			cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "EVENT="+tc.event, "STATUS="+tc.status, "DIAG="+tc.diag)
			out, err := cmd.CombinedOutput()
			code := 0
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				code = exit.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if code != tc.exit || !strings.Contains(string(out), tc.want) || tc.exit == 2 && !strings.Contains(string(out), "mismatches: 0") {
				t.Errorf("exit %d: %s", code, out)
			}
		})
	}
}
