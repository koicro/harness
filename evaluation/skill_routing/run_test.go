package routing

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// 実際の run.sh を1件だけ実行し、Claude の出力と終了状態を独立に変える。
func TestRouting(t *testing.T) {
	dir := t.TempDir()
	script, err := os.ReadFile("run.sh")
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"run.sh":            string(script),
		"routing_cases.tsv": "調査のみ\tdebugging\n",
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
		name, event, status, diag string
		exit                      int
		want                      string
	}{
		{"exact", skill, "0", "", 0, "engineering-harness:debugging"},
		{"foreign", strings.Replace(skill, "engineering-harness", "another", 1), "0", "", 1, "another:debugging"},
		{"none", `{"type":"result","subtype":"success"}`, "0", "", 1, "(none)"},
		{"first-only", strings.Replace(skill, "engineering-harness", "another", 1) + "\n" + skill, "0", "", 1, "another:debugging"},
		{"result error", skill + "\n" + `{"type":"result","subtype":"error_during_execution","is_error":true}`, "0", "", 2, "cli_error"},
		{"failed", skill, "1", "", 2, "cli_error"},
		{"timeout", skill, "124", "", 2, "timeout"},
		{"auth", "", "1", "Invalid API key", 2, "auth_error"},
		{"invalid", skill + "\nbroken", "0", "", 2, "parse_error"},
		{"empty", "", "0", "", 2, "parse_error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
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
