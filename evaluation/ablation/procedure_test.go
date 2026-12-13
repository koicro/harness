package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReplaceSection(t *testing.T) {
	text := "# 題\n\n## 前\n\n前の本文\n\n## 手順\n\n1. 一\n### 小見出し\n2. 二\n\n## 後\n\n後の本文\n"
	updated, original, err := ReplaceSection(text, "手順", "## 基準\n\n- 一\n")
	if err != nil {
		t.Fatal(err)
	}
	if want := "## 手順\n\n1. 一\n### 小見出し\n2. 二\n\n"; original != want {
		t.Errorf("original = %q, want %q", original, want)
	}
	if want := "# 題\n\n## 前\n\n前の本文\n\n## 基準\n\n- 一\n\n## 後\n\n後の本文\n"; updated != want {
		t.Errorf("updated = %q, want %q", updated, want)
	}

	// 最後の節を置き換えても、末尾に空行を足さない。
	updated, _, err = ReplaceSection("## 手順\n\n1. 一\n", "手順", "## 基準\n\n- 一\n")
	if err != nil || updated != "## 基準\n\n- 一\n" {
		t.Errorf("last section: %q, %v", updated, err)
	}

	if _, _, err := ReplaceSection(text, "ない節", "## x\n"); err == nil {
		t.Error("missing section: no error")
	}
}

func TestApplySectionOverridesDetectsDrift(t *testing.T) {
	root, dir := t.TempDir(), t.TempDir()
	refs := filepath.Join(root, "references")
	if err := os.MkdirAll(refs, 0o755); err != nil {
		t.Fatal(err)
	}
	section := "## 手順\n\n1. 一\n"
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(refs, "X.md"), "# X\n\n"+section)
	override := func(hash string) string {
		return "---\nreference: X.md\nsection: 手順\noriginal_sha256: " + hash + "\n---\n## 基準\n\n- 一\n"
	}

	write(filepath.Join(dir, "X.md"), override(strings.Repeat("0", 64)))
	err := ApplySectionOverrides(root, dir)
	if err == nil || !strings.Contains(err.Error(), sha256Hex(section)) {
		t.Fatalf("drift: err = %v, want the actual hash in the message", err)
	}

	write(filepath.Join(dir, "X.md"), override(sha256Hex(section)))
	if err := ApplySectionOverrides(root, dir); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(refs, "X.md")); string(data) != "# X\n\n## 基準\n\n- 一\n" {
		t.Errorf("applied: %q", data)
	}
}

// 仕様復元を除くすべての詳細設計に材料があり、現在のプラグインに当てはまること。
func TestProcedureMatchesPlugin(t *testing.T) {
	overrides, err := LoadOverrides(ProcedureDir)
	if err != nil {
		t.Fatal(err)
	}
	covered := map[string]bool{}
	for _, o := range overrides {
		covered[o.Reference] = true
	}
	for _, r := range References {
		want := r.Skill != "spec-reconstruction"
		if covered[r.Reference] != want {
			t.Errorf("%s: covered = %v, want %v", r.Reference, covered[r.Reference], want)
		}
	}

	out := t.TempDir()
	names, err := BuildVariants(filepath.Join(Root, "plugin"), out)
	if err != nil {
		t.Fatal(err)
	}
	if names[1] != Procedure {
		t.Fatalf("names = %v", names)
	}
	for _, r := range References {
		full, err := os.ReadFile(filepath.Join(out, "full", "references", r.Reference))
		if err != nil {
			t.Fatal(err)
		}
		procedure, err := os.ReadFile(filepath.Join(out, Procedure, "references", r.Reference))
		if err != nil {
			t.Fatal(err)
		}
		if changed := string(full) != string(procedure); changed != covered[r.Reference] {
			t.Errorf("%s: changed = %v, want %v", r.Reference, changed, covered[r.Reference])
		}
	}
}
