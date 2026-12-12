// Package skills は、プラグインの Skill とその詳細設計の対応を持つ。
// 比較評価の版の作成（ablation の variants）と文書の検査（check_docs）が使う。
package skills

// Reference は Skill と、その詳細設計のファイル名（plugin/references/ の下）。
type Reference struct{ Skill, Reference string }

// References は版を作る順に並べた Skill と詳細設計。
var References = []Reference{
	{"codebase-analysis", "CODEBASE_ANALYSIS.md"},
	{"software-design", "SOFTWARE_DESIGN.md"},
	{"code-quality-engineering", "CODE_QUALITY_ENGINEERING.md"},
	{"implementation-workflow", "IMPLEMENTATION_WORKFLOW.md"},
	{"implementation-review", "IMPLEMENTATION_REVIEW.md"},
	{"spec-reconstruction", "SPEC_RECONSTRUCTION.md"},
	{"debugging", "DEBUGGING.md"},
}

// ReferenceOf は Skill の詳細設計のファイル名を返す。ない Skill なら空文字。
func ReferenceOf(skill string) string {
	for _, r := range References {
		if r.Skill == skill {
			return r.Reference
		}
	}
	return ""
}
