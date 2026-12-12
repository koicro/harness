package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/koicro/harness/evaluation/internal/evalutil"
)

func TestLoadTaskKeepsGeneratorOrder(t *testing.T) {
	task, err := LoadTask("shop")
	if err != nil {
		t.Fatal(err)
	}
	want := []Generator{{5, 4}, {6, 5}}
	if len(task.Generators) != len(want) || task.Generators[0] != want[0] || task.Generators[1] != want[1] {
		t.Errorf("generators %v, want %v", task.Generators, want)
	}
	ledger, err := LoadTask("ledger")
	if err != nil {
		t.Fatal(err)
	}
	if ledger.Prelude == "" || len(ledger.Env) != 1 || !strings.HasPrefix(ledger.Env[0], "LEDGER_BASE_DATA=/") {
		t.Errorf("ledger prelude or env not loaded: %v", ledger.Env)
	}
}

func TestReferenceVersionSetsDefaultFeatures(t *testing.T) {
	task, err := LoadTask("ledger")
	if err != nil {
		t.Fatal(err)
	}
	dir, err := task.ReferenceVersion(2, filepath.Join(t.TempDir(), "ref2"))
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile(filepath.Join(dir, "Cargo.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(manifest), "[features]\ndefault = [\"level2\"]\n") {
		t.Errorf("manifest:\n%s", manifest)
	}
	if evalutil.Exists(filepath.Join(dir, "target")) {
		t.Error("target was copied")
	}
}

func TestParseTranscript(t *testing.T) {
	lines := []string{
		`{"type": "system", "subtype": "init", "model": "m1"}`,
		`{"type": "assistant", "message": {"content": [{"type": "tool_use", "name": "Skill", "input": {"skill": "engineering-harness:implementation-workflow"}}]}}`,
		`{"type": "result", "result": "一区切り", "subtype": "success", "num_turns": 3, "total_cost_usd": 0.5, "duration_ms": 2500}`,
		`{"type": "assistant", "message": {"content": [{"type": "tool_use", "name": "Agent", "input": {"subagent_type": "reviewer"}}]}}`,
		`{"type": "result", "result": "完了", "subtype": "success", "num_turns": 2, "total_cost_usd": 0.75, "duration_ms": 1000}`,
	}
	encoded, err := evalutil.Encode(ParseTranscript(lines))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"skills": ["implementation-workflow"], "agents": ["reviewer"], "report": "完了", "model": "m1", "subtype": "success", "turns": 5, "cost_usd": 0.75, "duration_s": 3}`
	if string(encoded) != want {
		t.Errorf("got  %s\nwant %s", encoded, want)
	}

	limited := ParseTranscript([]string{
		`{"type": "rate_limit_event", "rate_limit_info": {"status": "rejected"}}`,
		`{"type": "result", "result": "ok"}`,
	})
	if keys := strings.Join(limited.Keys(), ","); keys != "skills,agents,report,model,rate_limited,subtype,turns,cost_usd,duration_s" {
		t.Errorf("keys %s", keys)
	}
	synthetic := ParseTranscript([]string{`{"type": "result", "result": "You've hit your usage limit"}`})
	if !synthetic.Has("rate_limited") {
		t.Error("synthetic rate limit response not detected")
	}
}

func TestSummarizeChecksAndJSON(t *testing.T) {
	checks := []GradeCheck{
		{Name: "gen_step3", Pass: true},
		{Name: "hidden_step1", Pass: false, Hidden: true, Compiled: true, Passed: 1, Failed: 2,
			Tests: []string{"feature_a", "cross_b", "cross_c"}, FailedTests: []string{"cross_b", "cross_c"}, Detail: "x"},
	}
	encoded, err := evalutil.Encode(SummarizeChecks(checks))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"checks": [{"name": "gen_step3", "pass": true, "detail": ""}, ` +
		`{"name": "hidden_step1", "pass": false, "compiled": true, "passed": 1, "failed": 2, ` +
		`"tests": ["feature_a", "cross_b", "cross_c"], "failed_tests": ["cross_b", "cross_c"], "detail": "x"}], ` +
		`"hidden_passed": 1, "hidden_failed": 2, "pass": false, "feature_total": 1, "feature_failed": 0, "cross_total": 2, "cross_failed": 2}`
	if string(encoded) != want {
		t.Errorf("got  %s\nwant %s", encoded, want)
	}
}

func TestSumCountsAndFailedTests(t *testing.T) {
	output := "test result: FAILED. 3 passed; 1 failed; 0 ignored\nfailures:\n    cross_x\n\ntest result: ok. 2 passed; 0 failed\n"
	passed, failed, compiled := sumCounts(output)
	if passed != 5 || failed != 1 || !compiled {
		t.Errorf("got %d %d %v", passed, failed, compiled)
	}
	if got := failedTest.FindAllStringSubmatch(output, -1); len(got) != 1 || got[0][1] != "cross_x" {
		t.Errorf("failed tests %v", got)
	}
}

func TestPyLineCount(t *testing.T) {
	for text, want := range map[string]int{"": 0, "a": 1, "a\n": 1, "a\nb": 2, "a\r\nb\r\n": 2, "\n\n": 2, "a\rb": 2} {
		if got := pyLineCount(text); got != want {
			t.Errorf("pyLineCount(%q) = %d, want %d", text, got, want)
		}
	}
}

// TestRecordsRoundTrip は、記録済みの結果を読み書きしても書式が変わらないことを確かめる（regrade の前提）。
func TestRecordsRoundTrip(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("results", "*.jsonl"))
	if err != nil || len(files) == 0 {
		t.Fatal("no results", err)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
			record := evalutil.NewOrderedMap()
			if err := json.Unmarshal([]byte(line), record); err != nil {
				t.Fatalf("%s:%d: %v", file, i+1, err)
			}
			encoded, err := evalutil.Encode(record)
			if err != nil {
				t.Fatal(err)
			}
			if string(encoded) != line {
				t.Errorf("%s:%d changed on round trip", file, i+1)
				break
			}
		}
	}
}

func TestMutantsTargetExistingText(t *testing.T) {
	for name, mutants := range Mutants {
		task, err := LoadTask(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range mutants {
			if m.Step < 1 || m.Step > task.LastStep {
				t.Errorf("%s/%s: step %d out of range", name, m.Name, m.Step)
			}
			for _, e := range m.Edits {
				source, err := os.ReadFile(filepath.Join(task.Reference, e.File))
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(source), e.Old) {
					t.Errorf("%s/%s: text not found in %s", name, m.Name, e.File)
				}
			}
		}
	}
}
