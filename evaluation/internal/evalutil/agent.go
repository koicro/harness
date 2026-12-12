package evalutil

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// AgentTools は評価されるエージェントに許す道具（evaluation/evolution と evaluation/judgment で共通）。
var AgentTools = strings.Join([]string{
	"Skill", "Agent", "Read", "Edit", "Write", "Glob", "Grep",
	"Bash(cargo:*)", "Bash(rustc:*)", "Bash(rustfmt:*)", "Bash(git:*)", "Bash(ls:*)", "Bash(cat:*)",
	"Bash(grep:*)", "Bash(find:*)", "Bash(head:*)", "Bash(tail:*)", "Bash(sed -n:*)", "Bash(wc:*)",
	"Bash(mkdir:*)",
}, ",")

// PluginName は評価するプラグインの名前。
const PluginName = "engineering-harness"

func number(v any) float64 {
	n, _ := v.(float64)
	return n
}

// ParseTranscript は claude -p --output-format stream-json の各行を、記録の欄にまとめる。
func ParseTranscript(lines []string) *OrderedMap {
	info := NewOrderedMap()
	skills, agents := []string{}, []string{}
	info.Set("skills", skills)
	info.Set("agents", agents)
	info.Set("report", nil)
	info.Set("model", nil)
	info.Set("claude_code_version", nil)
	info.Set("plugin_version", nil)
	var turns, cost, duration float64
	for _, line := range lines {
		var event map[string]any
		if json.Unmarshal([]byte(line), &event) != nil {
			continue
		}
		switch event["type"] {
		case "rate_limit_event":
			limit, _ := event["rate_limit_info"].(map[string]any)
			if limit["status"] == "rejected" {
				info.Set("rate_limited", true)
			}
		case "system":
			if event["subtype"] != "init" {
				continue
			}
			info.Set("model", event["model"])
			info.Set("claude_code_version", event["claude_code_version"])
			// --plugin-dir で渡した版は、インストール済みの同名のプラグインに代わって読み込まれるはずだが、
			// 二重に読み込まれたら分かるよう、すべての版をカンマでつないで残す。
			// 利用者の設定や組織の配布で入るほかのプラグインも、群の差に混ざりうるので残す。
			// 結果は公開のリポジトリに置くので、名前は残さず数だけにする。
			plugins, _ := event["plugins"].([]any)
			versions, others := []string{}, 0
			for _, raw := range plugins {
				plugin, _ := raw.(map[string]any)
				if plugin["name"] == PluginName {
					version, ok := plugin["version"].(string)
					if !ok || version == "" {
						version = "?"
					}
					versions = append(versions, version)
				} else if plugin["path"] != "builtin" {
					others++
				}
			}
			if len(versions) > 0 {
				info.Set("plugin_version", strings.Join(versions, ","))
			} else {
				info.Set("plugin_version", nil)
			}
			info.Set("other_plugins", others)
		case "assistant":
			message, _ := event["message"].(map[string]any)
			content, _ := message["content"].([]any)
			for _, raw := range content {
				block, _ := raw.(map[string]any)
				if block["type"] != "tool_use" {
					continue
				}
				input, _ := block["input"].(map[string]any)
				switch block["name"] {
				case "Skill":
					skill, ok := input["skill"].(string)
					if !ok {
						skill = "?"
					}
					parts := strings.Split(skill, ":")
					skills = append(skills, parts[len(parts)-1])
				case "Agent":
					agent, ok := input["subagent_type"].(string)
					if !ok {
						agent = "?"
					}
					agents = append(agents, agent)
				}
			}
		case "result":
			// 背景で動く Agent（Reviewer など）を待つと、result が区切りごとに複数出る。
			// 費用はセッションの累計なので最大値、時間とターン数は区切りごとなので合計を取る。
			if Truthy(event["is_error"]) && !Truthy(event["total_cost_usd"]) {
				info.Set("no_model_call", true)
			}
			turns += number(event["num_turns"])
			cost = math.Max(cost, number(event["total_cost_usd"]))
			duration += math.RoundToEven(number(event["duration_ms"]) / 1000)
			info.Set("report", event["result"])
			info.Set("subtype", event["subtype"])
			info.Set("turns", turns)
			info.Set("cost_usd", cost)
			info.Set("duration_s", duration)
		}
	}
	info.Set("skills", skills)
	info.Set("agents", agents)
	report := ReportOf(info)
	// 利用上限に達すると、モデルを呼ばない合成の応答で result が成功として返る。作業は途中で止まっている。
	if strings.Contains(report, "hit your") && strings.Contains(report, "limit") {
		info.Set("rate_limited", true)
	}
	// ログインの期限が切れているときなど、モデルを呼ばずに result が成功（subtype）として返ることがある。
	// 作業は何もしていない。
	if strings.HasPrefix(report, "Failed to authenticate") {
		info.Set("no_model_call", true)
	}
	return info
}

// ReportOf は ParseTranscript の記録から報告を返す。
func ReportOf(info *OrderedMap) string {
	v, _ := info.Get("report")
	s, _ := v.(string)
	return s
}

// Stopped は、作業が途中で止まった（利用上限、モデルを呼ばない失敗）かを返す。
func Stopped(info *OrderedMap) (bool, string) {
	if info.Has("rate_limited") {
		return true, "利用上限"
	}
	if info.Has("no_model_call") {
		return true, "モデルを呼ばない失敗"
	}
	return false, ""
}

// RunAgent はエージェントを実行する。時間切れでも、それまでの標準出力を返す。
func RunAgent(command []string, dir string, timeout time.Duration, env []string) (string, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	// 時間切れで止めた後、子孫のプロセスが標準出力を開いたままでも、待ち続けない。
	cmd.WaitDelay = 10 * time.Second
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return stdout.String(), true, nil
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return "", false, err
	}
	return stdout.String(), false, nil
}

// UserMemoryDigest は利用者の CLAUDE.md のハッシュ（先頭 12 桁）。評価用のセッションにも読み込まれ、
// 振る舞いに混ざりうるので、変わったら分かるようにする。ファイルがなければ nil。
func UserMemoryDigest() any {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(home, ".claude", "CLAUDE.md"))
	if err != nil {
		return nil
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])[:12]
}

// DisableInstalledPlugin は、プラグインなしの群で claude に渡す引数。
// 利用者の設定でこのプラグインが有効だと、プラグインなしの群にもフックと Skill が入るので、--settings で無効にする。
// --plugin-dir で渡した版は同名のインストール済みの版に代わって読み込まれるので、プラグインありの群には要らない。
func DisableInstalledPlugin() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(home, ".claude", "plugins", "installed_plugins.json"))
	if err != nil {
		return nil
	}
	return disableArguments(data)
}

func disableArguments(installed []byte) []string {
	var file struct {
		Plugins map[string]json.RawMessage `json:"plugins"`
	}
	if json.Unmarshal(installed, &file) != nil {
		return nil
	}
	keys := []string{}
	for key := range file.Plugins {
		if strings.HasPrefix(key, PluginName+"@") {
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 {
		return nil
	}
	sort.Strings(keys)
	enabled := NewOrderedMap()
	for _, key := range keys {
		enabled.Set(key, false)
	}
	settings := NewOrderedMap()
	settings.Set("enabledPlugins", enabled)
	encoded, err := Encode(settings)
	if err != nil {
		return nil
	}
	return []string{"--settings", string(encoded)}
}
