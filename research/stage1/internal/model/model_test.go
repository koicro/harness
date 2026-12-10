package model

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestParseClaudeOutput(t *testing.T) {
	a, err := ParseClaudeOutput([]byte(`{"is_error":false,"result":"","structured_output":{"verdict":"hold","reason":"情報がない"},"duration_ms":1200,"usage":{"input_tokens":10,"cache_read_input_tokens":5,"output_tokens":7}}`))
	if err != nil || a.Verdict != "hold" || a.Reason != "情報がない" || a.InputTok != 15 || a.OutputTok != 7 {
		t.Fatalf("%+v, %v", a, err)
	}
	a, err = ParseClaudeOutput([]byte(`{"is_error":false,"result":"判断です {\"verdict\":\"reject\",\"reason\":\"別の規則\"}"}`))
	if err != nil || a.Verdict != "reject" {
		t.Fatalf("result の文章から取り出せない: %+v, %v", a, err)
	}
	if _, err := ParseClaudeOutput([]byte(`{"is_error":true,"result":"Claude usage limit reached"}`)); !errors.Is(err, ErrUsageLimit) {
		t.Fatalf("上限のエラーを見分けない: %v", err)
	}
	if _, err := ParseClaudeOutput([]byte(`{"is_error":false,"result":"{\"verdict\":\"\",\"reason\":\"x\"}"}`)); err == nil {
		t.Fatal("空の verdict を受け付けた")
	}
}

func TestParseClaudeStream(t *testing.T) {
	out := `{"type":"system","subtype":"init","claude_code_version":"2.1.341","tools":["Skill"],"skills":["quality"],"agents":["Explore"],"plugins":[{"name":"koicro-dev","source":"koicro-dev@inline"}],"mcp_servers":[]}
{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Skill","input":{"skill":"koicro-dev:quality"}}]}}
{"type":"assistant","message":{"content":[{"type":"tool_use","name":"StructuredOutput","input":{"verdict":"adopt","reason":"モデルに閉じる"}}]}}
{"type":"result","is_error":false,"result":"","duration_ms":900,"usage":{"input_tokens":3,"output_tokens":4}}
`
	a, err := ParseClaudeOutput([]byte(out))
	if err != nil || a.Verdict != "adopt" || a.Reason != "モデルに閉じる" {
		t.Fatalf("%+v, %v", a, err)
	}
	if a.Loaded == nil || a.Loaded.CLIVersion != "2.1.341" || !slices.Equal(a.Loaded.Plugins, []string{"koicro-dev@inline"}) ||
		!slices.Equal(a.Loaded.Skills, []string{"quality"}) || a.Loaded.MCPServers == nil {
		t.Fatalf("読み込んだものを取り出せない: %+v", a.Loaded)
	}
	if !slices.Equal(a.SkillsUsed, []string{"koicro-dev:quality"}) {
		t.Fatalf("読んだスキルを取り出せない: %v", a.SkillsUsed)
	}
	if _, err := ParseClaudeOutput([]byte(`{"type":"system","subtype":"init"}`)); err == nil {
		t.Fatal("result がない出力を受け付けた")
	}
}

func TestClaudeArgsIsolateOwnerEnvironment(t *testing.T) {
	c := &Claude{Model: "opus"}
	args := c.Args(Request{Schema: "{}"})
	joined := strings.Join(args, " ")
	for _, want := range []string{"--setting-sources  ", "--strict-mcp-config", "--tools Skill", "--no-session-persistence", "--output-format stream-json"} {
		if !strings.Contains(joined+" ", want) {
			t.Fatalf("%q がない: %v", want, args)
		}
	}
	if slices.Contains(args, "--plugin-dir") {
		t.Fatal("プラグインを指定しないのに --plugin-dir を渡した")
	}
	args = c.Args(Request{Schema: "{}", PluginDirs: []string{"/p/a", "/p/b"}})
	if !strings.Contains(strings.Join(args, " "), "--plugin-dir /p/a --plugin-dir /p/b") {
		t.Fatalf("プラグインを渡していない: %v", args)
	}
	if _, err := (&Command{Label: "x", Argv: []string{"true"}}).Judge(t.Context(), Request{PluginDirs: []string{"/p"}}); err == nil {
		t.Fatal("コマンドのモデルにプラグインを渡せてしまう")
	}
}

func TestParseSpecs(t *testing.T) {
	m, err := Parse("claude:opus:high")
	if err != nil || m.Name() != "claude/opus/high" {
		t.Fatalf("%v, %v", m, err)
	}
	if !slices.Contains(m.(*Claude).Args(Request{Schema: "{}"}), "--effort") {
		t.Fatal("effort を渡していない")
	}
	m, _ = Parse("claude:opus")
	if slices.Contains(m.(*Claude).Args(Request{Schema: "{}"}), "--effort") || m.Name() != "claude/opus" {
		t.Fatal("effort を指定しないのに渡した")
	}
	if m, err := Parse("cmd:gpt:./judge-gpt.sh --x"); err != nil || m.Name() != "cmd/gpt" {
		t.Fatalf("%v, %v", m, err)
	}
	for _, bad := range []string{"opus", "claude:", "cmd:gpt", "foo:bar"} {
		if _, err := Parse(bad); err == nil {
			t.Fatalf("%q を受け付けた", bad)
		}
	}
}
