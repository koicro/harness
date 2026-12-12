package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Skill を外すときは、他の文書からその詳細設計へのリンクを、リンクの文字だけに置き換える。
// リンク先がない状態でエージェントが読み込みに失敗すると、Skill の有無とは別の差が生じるためである。
// implementation-reviewer Agent（0.5.0 で廃止）は、読み込む文書が外れたらその行を消し、
// Implementation Review を外した版では Agent ごと取り除く。
// 説明文の中で外した Skill の名前に触れている箇所はそのまま残す。

// SkillReference は Skill と、その詳細設計のファイル名。
type SkillReference struct{ Skill, Reference string }

// References は版を作る順に並べた Skill と詳細設計。
var References = []SkillReference{
	{"codebase-analysis", "CODEBASE_ANALYSIS.md"},
	{"software-design", "SOFTWARE_DESIGN.md"},
	{"code-quality-engineering", "CODE_QUALITY_ENGINEERING.md"},
	{"implementation-workflow", "IMPLEMENTATION_WORKFLOW.md"},
	{"implementation-review", "IMPLEMENTATION_REVIEW.md"},
	{"spec-reconstruction", "SPEC_RECONSTRUCTION.md"},
	{"debugging", "DEBUGGING.md"},
}

const reviewerAgent = "agents/implementation-reviewer.md"

func referenceOf(skill string) string {
	for _, r := range References {
		if r.Skill == skill {
			return r.Reference
		}
	}
	panic("unknown skill: " + skill)
}

// RemoveSkill は root（プラグインの写し）から Skill の入口と詳細設計を取り除く。
func RemoveSkill(root, skill string) error {
	reference := referenceOf(skill)
	if err := os.RemoveAll(filepath.Join(root, "skills", skill)); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(root, "references", reference)); err != nil {
		return err
	}
	if skill == "implementation-review" {
		os.Remove(filepath.Join(root, reviewerAgent))
	}
	link := regexp.MustCompile(`\[([^\]]+)\]\((?:[./]*references/|)` + regexp.QuoteMeta(reference) + `\)`)
	agentLine := regexp.MustCompile(`(?m)^.*\$\{CLAUDE_PLUGIN_ROOT\}/references/` + regexp.QuoteMeta(reference) + `.*\n`)
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".md") {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(data)
		updated := agentLine.ReplaceAllString(link.ReplaceAllString(text, "$1"), "")
		if updated != text {
			return os.WriteFile(path, []byte(updated), 0o644)
		}
		return nil
	})
}

// BuildVariants は out に full と minus-<skill> の版を作り、その名前を返す。
// none（プラグインなし）はディレクトリを作らない。
func BuildVariants(plugin, out string) ([]string, error) {
	names := []string{"full"}
	for _, r := range References {
		names = append(names, "minus-"+r.Skill)
	}
	for _, name := range names {
		target := filepath.Join(out, name)
		if err := os.RemoveAll(target); err != nil {
			return nil, err
		}
		if err := CopyTree(plugin, target); err != nil {
			return nil, err
		}
		if name != "full" {
			if err := RemoveSkill(target, strings.TrimPrefix(name, "minus-")); err != nil {
				return nil, err
			}
		}
	}
	return names, nil
}

func variantsCommand(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: variants <plugin のディレクトリ> <出力先>")
	}
	plugin, err := filepath.Abs(args[0])
	if err != nil {
		return err
	}
	out, err := filepath.Abs(args[1])
	if err != nil {
		return err
	}
	names, err := BuildVariants(plugin, out)
	for _, name := range names {
		fmt.Println(name)
	}
	return err
}
