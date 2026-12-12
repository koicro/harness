package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// 配布する SKILL.md では name をフロントマターのトップレベルに1回だけ書く。
func skillName(lines []Line) string {
	if len(lines) == 0 || lines[0].Number != 1 || lines[0].Text != "---" {
		return ""
	}
	var name string
	for _, l := range lines[1:] {
		if l.Text == "---" {
			return name
		}
		if value, ok := strings.CutPrefix(l.Text, "name:"); ok {
			if name != "" {
				return ""
			}
			name = strings.TrimSpace(value)
		}
	}
	return ""
}

func numberedRule(lines []Line, prefix string) string {
	var result string
	for _, line := range lines {
		if text, ok := strings.CutPrefix(line.Text, prefix); ok {
			if result != "" {
				return ""
			}
			result = strings.TrimSpace(text)
		}
	}
	return result
}

func checkPlugin(root string, docs map[string][]Line, links map[string][]string) []string {
	var problems []string
	plugin := func(name string) string { return filepath.Join(root, "plugin", name) }
	var versions []string
	for _, name := range []string{"plugin.json", ".claude-plugin/plugin.json"} {
		var manifest struct {
			Version string `json:"version"`
		}
		path := plugin(name)
		data, err := os.ReadFile(path)
		if err != nil || json.Unmarshal(data, &manifest) != nil || strings.TrimSpace(manifest.Version) == "" {
			problems = append(problems, fmt.Sprintf("%s: missing or invalid version", path))
			continue
		}
		versions = append(versions, manifest.Version)
	}
	if len(versions) == 2 && versions[0] != versions[1] {
		problems = append(problems, fmt.Sprintf("plugin versions differ: %s and %s", versions[0], versions[1]))
	}
	common := numberedRule(docs[plugin("references/COMMON_RULES.md")], "4. ")
	hook := numberedRule(docs[plugin("hooks/verification-rules.md")], "5. ")
	if common == "" || hook != common {
		problems = append(problems, "COMMON_RULES.md 4 and verification-rules.md 5 must exist and match")
	}

	// README から直接リンクされていても、配布先の入口から読めない資料は検出する。
	seen := map[string]bool{}
	var visit func(string)
	visit = func(path string) {
		if seen[path] || !strings.HasPrefix(path, plugin("")+string(filepath.Separator)) {
			return
		}
		seen[path] = true
		for _, next := range links[path] {
			visit(next)
		}
	}
	visit(plugin("skills/spec-reconstruction/SKILL.md"))
	for _, file := range []string{"DIFF.md", "INTERFACE.md", "EXAMPLES.md"} {
		path := plugin("skills/spec-reconstruction/references/" + file)
		if _, exists := docs[path]; !exists || !seen[path] {
			problems = append(problems, "spec-reconstruction: missing or unreachable "+file)
		}
	}
	return problems
}
