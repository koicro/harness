package model

import (
	"errors"
	"slices"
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
	if _, err := ParseClaudeOutput([]byte(`{"is_error":false,"result":"{\"verdict\":\"maybe\",\"reason\":\"\"}"}`)); err == nil {
		t.Fatal("3 つ以外の判断を受け付けた")
	}
}

func TestParseSpecs(t *testing.T) {
	m, err := Parse("claude:opus:high")
	if err != nil || m.Name() != "claude/opus/high" {
		t.Fatalf("%v, %v", m, err)
	}
	if !slices.Contains(m.(*Claude).Args("{}"), "--effort") {
		t.Fatal("effort を渡していない")
	}
	m, _ = Parse("claude:opus")
	if slices.Contains(m.(*Claude).Args("{}"), "--effort") || m.Name() != "claude/opus" {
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
