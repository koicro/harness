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
	// Loaded は、モデルを呼んだ環境が起動時に読み込んだものである。分からなければ nil。
	Loaded *Loaded
	// SkillsUsed は、判断の途中でモデルが読んだスキルである。
	SkillsUsed []string
}

// Loaded は、Claude Code が起動時に読み込んだものの一覧である。
type Loaded struct {
	CLIVersion string   `json:"cli_version,omitempty"`
	Tools      []string `json:"tools"`
	Plugins    []string `json:"plugins"`
	Skills     []string `json:"skills"`
	Agents     []string `json:"agents"`
	MCPServers []string `json:"mcp_servers"`
}

// Request は 1 回の判断の依頼である。PluginDirs を指定すると、そのプラグインだけを読み込ませ、
// モデルが Skill ツールでスキルを読めるようにする。
type Request struct {
	Prompt     string
	Schema     string
	PluginDirs []string
}

// Model は、依頼を受け取り、判断を返す。
type Model interface {
	Name() string
	Judge(ctx context.Context, req Request) (Answer, error)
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

// Claude は Claude Code の CLI を、保存なしの 1 回の実行で呼ぶ。
// 持ち主の環境が判断に混ざらないように、設定のファイル(ユーザー、プロジェクト、ローカル)を読ませない。
// これで CLAUDE.md、ユーザーのスキル、インストールしたプラグイン、設定のフック、MCP が外れる。
// 作業ディレクトリは空の一時ディレクトリにする。使えるツールは Skill だけにし、どの条件でも同じにする。
// スキルの条件では、指定したプラグインだけを --plugin-dir で読み込む。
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

func (c *Claude) Args(req Request) []string {
	args := []string{"-p", "--model", c.Model, "--output-format", "stream-json", "--verbose",
		"--json-schema", req.Schema, "--tools", "Skill", "--setting-sources", "", "--strict-mcp-config",
		"--no-session-persistence", "--system-prompt", systemPrompt}
	for _, d := range req.PluginDirs {
		args = append(args, "--plugin-dir", d)
	}
	if c.Effort != "" {
		args = append(args, "--effort", c.Effort)
	}
	return args
}

func (c *Claude) Judge(ctx context.Context, req Request) (Answer, error) {
	dir, err := os.MkdirTemp("", "stage1-judge-")
	if err != nil {
		return Answer{}, err
	}
	defer os.RemoveAll(dir)
	bin := c.Bin
	if bin == "" {
		bin = "claude"
	}
	cmd := exec.CommandContext(ctx, bin, c.Args(req)...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(req.Prompt)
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

type claudeEvent struct {
	Type    string `json:"type"`
	Subtype string `json:"subtype"`
	// system/init
	Version string   `json:"claude_code_version"`
	Tools   []string `json:"tools"`
	Skills  []string `json:"skills"`
	Agents  []string `json:"agents"`
	Plugins []struct {
		Name   string `json:"name"`
		Source string `json:"source"`
	} `json:"plugins"`
	MCPServers []struct {
		Name string `json:"name"`
	} `json:"mcp_servers"`
	// assistant
	Message struct {
		Content []struct {
			Type  string          `json:"type"`
			Name  string          `json:"name"`
			Input json.RawMessage `json:"input"`
		} `json:"content"`
	} `json:"message"`
	// result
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

// ParseClaudeOutput は claude -p の出力から判断を取り出す。出力は stream-json の行の並びとして読み、
// 起動時の init から読み込んだものを、assistant の Skill の呼び出しから読んだスキルを、result から判断を取る。
// --output-format json の 1 つのオブジェクトも、result の 1 行として読める。
func ParseClaudeOutput(b []byte) (Answer, error) {
	var a Answer
	var res *claudeEvent
	var structured json.RawMessage
	for _, line := range bytes.Split(b, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		var e claudeEvent
		if err := json.Unmarshal(line, &e); err != nil {
			continue
		}
		switch {
		case e.Type == "system" && e.Subtype == "init":
			l := &Loaded{CLIVersion: e.Version, Tools: nonNil(e.Tools), Skills: nonNil(e.Skills), Agents: nonNil(e.Agents),
				Plugins: []string{}, MCPServers: []string{}}
			for _, p := range e.Plugins {
				l.Plugins = append(l.Plugins, p.Source)
			}
			for _, m := range e.MCPServers {
				l.MCPServers = append(l.MCPServers, m.Name)
			}
			a.Loaded = l
		case e.Type == "assistant":
			for _, c := range e.Message.Content {
				if c.Type != "tool_use" {
					continue
				}
				switch c.Name {
				case "Skill":
					var in struct {
						Skill string `json:"skill"`
					}
					if json.Unmarshal(c.Input, &in) == nil && in.Skill != "" {
						a.SkillsUsed = append(a.SkillsUsed, in.Skill)
					}
				case "StructuredOutput":
					structured = c.Input
				}
			}
		case e.Type == "result" || e.Type == "":
			res = &e
		}
	}
	if res == nil {
		return a, errors.New("Claude Code の出力に result がない")
	}
	a.InputTok = res.Usage.InputTokens + res.Usage.CacheCreationTokens + res.Usage.CacheReadTokens
	a.OutputTok = res.Usage.OutputTokens
	a.Duration = time.Duration(res.DurationMS) * time.Millisecond
	if res.IsError {
		if isLimit(res.Result) {
			return a, fmt.Errorf("%w: %s", ErrUsageLimit, res.Result)
		}
		return a, fmt.Errorf("Claude Code がエラーを返した: %s", res.Result)
	}
	body := []byte(res.StructuredOutput)
	if len(body) == 0 || string(body) == "null" {
		body = []byte(structured)
	}
	if len(body) == 0 || string(body) == "null" {
		body = []byte(res.Result)
	}
	v, r, err := parseVerdict(body)
	a.Verdict, a.Reason = v, r
	return a, err
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func isLimit(s string) bool {
	s = strings.ToLower(s)
	return strings.Contains(s, "usage limit") || strings.Contains(s, "rate limit") || strings.Contains(s, "limit reached")
}

// parseVerdict は、応答から {"verdict", "reason"} の JSON を取り出す。verdict が取りうる値は、呼び出し側が確かめる。前後に文章があれば、最初の { から最後の } までを読む。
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
	if v.Verdict == "" {
		return "", v.Reason, errors.New("応答の verdict が空である")
	}
	return v.Verdict, v.Reason, nil
}

// Command は、プロンプトを標準入力に渡し、標準出力に {"verdict", "reason"} の JSON を返すコマンドである。
// GPT や Gemini の CLI は、この形に合わせる小さなスクリプトを書いて呼ぶ。応答の JSON Schema は、
// 環境変数 JUDGE_SCHEMA で渡す。消費量は記録しない。
type Command struct {
	Label string
	Argv  []string
}

func (c *Command) Name() string { return "cmd/" + c.Label }

func (c *Command) Judge(ctx context.Context, req Request) (Answer, error) {
	if len(req.PluginDirs) > 0 {
		return Answer{}, errors.New("コマンドのモデルには Claude Code のプラグインを読み込めない")
	}
	cmd := exec.CommandContext(ctx, c.Argv[0], c.Argv[1:]...)
	cmd.Stdin = strings.NewReader(req.Prompt)
	cmd.Env = append(os.Environ(), "JUDGE_SCHEMA="+req.Schema)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	start := time.Now()
	if err := cmd.Run(); err != nil {
		return Answer{Duration: time.Since(start)}, fmt.Errorf("%v: %s", err, strings.TrimSpace(errOut.String()))
	}
	v, r, err := parseVerdict(out.Bytes())
	return Answer{Verdict: v, Reason: r, Duration: time.Since(start)}, err
}
