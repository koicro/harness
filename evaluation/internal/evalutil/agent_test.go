package evalutil

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseTranscript(t *testing.T) {
	lines := []string{
		`{"type": "system", "subtype": "init", "model": "m1"}`,
		`{"type": "assistant", "message": {"content": [{"type": "tool_use", "name": "Skill", "input": {"skill": "engineering-harness:implementation-workflow"}}]}}`,
		`{"type": "result", "result": "一区切り", "subtype": "success", "num_turns": 3, "total_cost_usd": 0.5, "duration_ms": 2500}`,
		`{"type": "assistant", "message": {"content": [{"type": "tool_use", "name": "Agent", "input": {"subagent_type": "reviewer"}}]}}`,
		`{"type": "result", "result": "完了", "subtype": "success", "num_turns": 2, "total_cost_usd": 0.75, "duration_ms": 1000}`,
	}
	encoded, err := Encode(ParseTranscript(lines))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"skills": ["implementation-workflow"], "agents": ["reviewer"], "report": "完了", "model": "m1", "claude_code_version": null, "plugin_version": null, "other_plugins": 0, "subtype": "success", "turns": 5, "cost_usd": 0.75, "duration_s": 3}`
	if string(encoded) != want {
		t.Errorf("got  %s\nwant %s", encoded, want)
	}

	limited := ParseTranscript([]string{
		`{"type": "rate_limit_event", "rate_limit_info": {"status": "rejected"}}`,
		`{"type": "result", "result": "ok"}`,
	})
	if keys := strings.Join(limited.Keys(), ","); keys != "skills,agents,report,model,claude_code_version,plugin_version,rate_limited,subtype,turns,cost_usd,duration_s" {
		t.Errorf("keys %s", keys)
	}
	synthetic := ParseTranscript([]string{`{"type": "result", "result": "You've hit your usage limit"}`})
	if stopped, reason := Stopped(synthetic); !stopped || reason != "利用上限" {
		t.Errorf("synthetic rate limit response: %v %s", stopped, reason)
	}
}

func TestParseTranscriptRecordsLoadedPlugins(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "transcript.json"))
	if err != nil {
		t.Fatal(err)
	}
	var events []map[string]any
	if err := json.Unmarshal(data, &events); err != nil {
		t.Fatal(err)
	}
	// 同じ名前のプラグインが2つ読み込まれたら、両方の版を残す。版のないものは ? にする。
	// 組み込み（builtin）でないほかのプラグインは、名前を残さず数だけ残す。
	events[0]["plugins"] = []any{
		map[string]any{"name": PluginName, "version": "0.7.4-g1", "path": "/p/g1"},
		map[string]any{"name": PluginName, "path": "/p/installed"},
		map[string]any{"name": "other", "version": "1.0.0", "path": "/p/other"},
		map[string]any{"name": "builtin-tools", "path": "builtin"},
	}
	var lines []string
	for _, event := range events {
		line, err := json.Marshal(event)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, string(line))
	}
	encoded, err := Encode(ParseTranscript(lines))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"skills": [], "agents": [], "report": "完了", "model": "m1", "claude_code_version": "2.1.332", "plugin_version": "0.7.4-g1,?", "other_plugins": 1, "subtype": "success", "turns": 1, "cost_usd": 0.1, "duration_s": 1}`
	if string(encoded) != want {
		t.Errorf("got  %s\nwant %s", encoded, want)
	}
}

func TestParseTranscriptDetectsNoModelCall(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "transcript.json"))
	if err != nil {
		t.Fatal(err)
	}
	var events []map[string]any
	if err := json.Unmarshal(data, &events); err != nil {
		t.Fatal(err)
	}
	result := events[1]
	// ログインの期限切れでは、モデルを呼ばずに費用 0 の誤りが返る。subtype は success のこともある。
	result["result"] = "Failed to authenticate. API Error: 401"
	result["is_error"] = true
	result["total_cost_usd"] = 0
	line, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	failed := ParseTranscript([]string{string(line)})
	if keys := strings.Join(failed.Keys(), ","); keys != "skills,agents,report,model,claude_code_version,plugin_version,no_model_call,subtype,turns,cost_usd,duration_s" {
		t.Errorf("keys %s", keys)
	}
	if stopped, reason := Stopped(failed); !stopped || reason != "モデルを呼ばない失敗" {
		t.Errorf("no model call: %v %s", stopped, reason)
	}
	// 誤りでも費用がかかっていれば、モデルは呼ばれている。
	result["result"] = "途中で失敗"
	result["subtype"] = "error_during_execution"
	result["total_cost_usd"] = 0.2
	if line, err = json.Marshal(result); err != nil {
		t.Fatal(err)
	}
	if stopped, _ := Stopped(ParseTranscript([]string{string(line)})); stopped {
		t.Error("a charged error was taken as no model call")
	}
	// 誤りの印も費用もなくても、認証の失敗の文で始まる報告は、モデルを呼んでいない。
	result["result"] = "Failed to authenticate"
	result["subtype"] = "success"
	delete(result, "is_error")
	delete(result, "total_cost_usd")
	if line, err = json.Marshal(result); err != nil {
		t.Fatal(err)
	}
	if !ParseTranscript([]string{string(line)}).Has("no_model_call") {
		t.Error("authentication failure not detected")
	}
}

func TestDisableArguments(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "installed_plugins.json"))
	if err != nil {
		t.Fatal(err)
	}
	var installed map[string]any
	if err := json.Unmarshal(data, &installed); err != nil {
		t.Fatal(err)
	}
	installed["plugins"] = map[string]any{PluginName + "@market-b": []any{}, "other@market": []any{}, PluginName + "@market-a": []any{}}
	content, err := json.Marshal(installed)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(disableArguments(content), " ")
	want := `--settings {"enabledPlugins": {"engineering-harness@market-a": false, "engineering-harness@market-b": false}}`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	installed["plugins"] = map[string]any{"other@market": []any{}}
	if content, err = json.Marshal(installed); err != nil {
		t.Fatal(err)
	}
	if args := disableArguments(content); args != nil {
		t.Errorf("no installed copy, got %v", args)
	}
}
