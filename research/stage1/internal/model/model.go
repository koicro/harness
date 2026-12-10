// Package model は、判断を頼むモデルを呼ぶ。モデルの種類ごとの違いはここに閉じ込める。
package model

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Answer はモデルの判断と消費量である。
type Answer struct {
	Verdict   string
	Reason    string
	InputTok  int
	OutputTok int
	Duration  time.Duration
}

// Model は、プロンプトと応答の JSON Schema を受け取り、判断を返す。
type Model interface {
	Name() string
	Judge(ctx context.Context, prompt, schema string) (Answer, error)
}

// ErrUsageLimit は、利用量の上限に達して、続けても失敗することを示す。
var ErrUsageLimit = errors.New("利用量の上限に達した")

// Parse は "claude:<model>:<effort>" か "cmd:<名前>:<コマンド>" の形の指定から Model を作る。
// effort を空にすると、Claude Code の既定の effort を使う。
func Parse(spec string) (Model, error) {
	kind, rest, ok := strings.Cut(spec, ":")
	if !ok {
		return nil, fmt.Errorf("モデルの指定 %q に種類がない", spec)
	}
	switch kind {
	case "claude":
		m, effort, _ := strings.Cut(rest, ":")
		if m == "" {
			return nil, fmt.Errorf("モデルの指定 %q にモデルの名前がない", spec)
		}
		return &Claude{Model: m, Effort: effort}, nil
	case "cmd":
		name, command, ok := strings.Cut(rest, ":")
		if !ok || name == "" || strings.TrimSpace(command) == "" {
			return nil, fmt.Errorf("モデルの指定 %q は cmd:<名前>:<コマンド> の形でない", spec)
		}
		return &Command{Label: name, Argv: strings.Fields(command)}, nil
	}
	return nil, fmt.Errorf("モデルの種類 %q を知らない", kind)
}

const systemPrompt = "あなたはコードの変更を採るかを判断するレビュアーです。渡された情報だけから判断し、ツールは使わず、指定された JSON の形だけで答えます。"

// Claude は Claude Code の CLI を、ツールなし、保存なしの 1 回の実行で呼ぶ。
// 作業ディレクトリは空の一時ディレクトリにし、リポジトリの CLAUDE.md を読ませない。
type Claude struct {
	Model  string
	Effort string
	Bin    string // 空なら PATH の claude
}

func (c *Claude) Name() string {
	if c.Effort == "" {
		return "claude/" + c.Model
	}
	return "claude/" + c.Model + "/" + c.Effort
}

func (c *Claude) Args(schema string) []string {
	args := []string{"-p", "--model", c.Model, "--output-format", "json", "--json-schema", schema,
		"--tools", "", "--no-session-persistence", "--system-prompt", systemPrompt}
	if c.Effort != "" {
		args = append(args, "--effort", c.Effort)
	}
	return args
}

func (c *Claude) Judge(ctx context.Context, prompt, schema string) (Answer, error) {
	dir, err := os.MkdirTemp("", "stage1-judge-")
	if err != nil {
		return Answer{}, err
	}
	defer os.RemoveAll(dir)
	bin := c.Bin
	if bin == "" {
		bin = "claude"
	}
	cmd := exec.CommandContext(ctx, bin, c.Args(schema)...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(prompt)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	start := time.Now()
	runErr := cmd.Run()
	a, perr := ParseClaudeOutput(out.Bytes())
	if a.Duration == 0 {
		a.Duration = time.Since(start)
	}
	if perr != nil {
		if runErr != nil {
			return a, fmt.Errorf("%v: %v: %s", runErr, perr, strings.TrimSpace(errOut.String()))
		}
		return a, perr
	}
	return a, nil
}

type claudeOutput struct {
	IsError          bool            `json:"is_error"`
	Result           string          `json:"result"`
	StructuredOutput json.RawMessage `json:"structured_output"`
	DurationMS       int64           `json:"duration_ms"`
	Usage            struct {
		InputTokens         int `json:"input_tokens"`
		CacheCreationTokens int `json:"cache_creation_input_tokens"`
		CacheReadTokens     int `json:"cache_read_input_tokens"`
		OutputTokens        int `json:"output_tokens"`
	} `json:"usage"`
}

// ParseClaudeOutput は claude -p --output-format json の出力から判断を取り出す。
func ParseClaudeOutput(b []byte) (Answer, error) {
	var o claudeOutput
	if err := json.Unmarshal(bytes.TrimSpace(b), &o); err != nil {
		return Answer{}, fmt.Errorf("Claude Code の出力を読めない: %w", err)
	}
	a := Answer{
		InputTok:  o.Usage.InputTokens + o.Usage.CacheCreationTokens + o.Usage.CacheReadTokens,
		OutputTok: o.Usage.OutputTokens,
		Duration:  time.Duration(o.DurationMS) * time.Millisecond,
	}
	if o.IsError {
		if isLimit(o.Result) {
			return a, fmt.Errorf("%w: %s", ErrUsageLimit, o.Result)
		}
		return a, fmt.Errorf("Claude Code がエラーを返した: %s", o.Result)
	}
	body := []byte(o.StructuredOutput)
	if len(body) == 0 || string(body) == "null" {
		body = []byte(o.Result)
	}
	v, r, err := parseVerdict(body)
	a.Verdict, a.Reason = v, r
	return a, err
}

func isLimit(s string) bool {
	s = strings.ToLower(s)
	return strings.Contains(s, "usage limit") || strings.Contains(s, "rate limit") || strings.Contains(s, "limit reached")
}

// parseVerdict は、応答から {"verdict", "reason"} の JSON を取り出す。前後に文章があれば、最初の { から最後の } までを読む。
func parseVerdict(b []byte) (string, string, error) {
	s := strings.TrimSpace(string(b))
	if i, j := strings.Index(s, "{"), strings.LastIndex(s, "}"); i >= 0 && j > i {
		s = s[i : j+1]
	}
	var v struct {
		Verdict string `json:"verdict"`
		Reason  string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return "", "", fmt.Errorf("応答に判断の JSON がない: %w", err)
	}
	switch v.Verdict {
	case "adopt", "reject", "hold":
		return v.Verdict, v.Reason, nil
	}
	return "", v.Reason, fmt.Errorf("応答の verdict %q が adopt、reject、hold のどれでもない", v.Verdict)
}

// Command は、プロンプトを標準入力に渡し、標準出力に {"verdict", "reason"} の JSON を返すコマンドである。
// GPT や Gemini の CLI は、この形に合わせる小さなスクリプトを書いて呼ぶ。応答の JSON Schema は、
// 環境変数 JUDGE_SCHEMA で渡す。消費量は記録しない。
type Command struct {
	Label string
	Argv  []string
}

func (c *Command) Name() string { return "cmd/" + c.Label }

func (c *Command) Judge(ctx context.Context, prompt, schema string) (Answer, error) {
	cmd := exec.CommandContext(ctx, c.Argv[0], c.Argv[1:]...)
	cmd.Stdin = strings.NewReader(prompt)
	cmd.Env = append(os.Environ(), "JUDGE_SCHEMA="+schema)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	start := time.Now()
	if err := cmd.Run(); err != nil {
		return Answer{Duration: time.Since(start)}, fmt.Errorf("%v: %s", err, strings.TrimSpace(errOut.String()))
	}
	v, r, err := parseVerdict(out.Bytes())
	return Answer{Verdict: v, Reason: r, Duration: time.Since(start)}, err
}
