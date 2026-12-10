package study

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFleissKappa(t *testing.T) {
	// Fleiss (1971) の例を小さくした手計算の値: 3 項目、評価者 2 人
	// 項目 1 は 2 人とも adopt、項目 2 は 2 人とも reject、項目 3 は意見が分かれる
	// P̄ = (1 + 1 + 0) / 3 = 2/3、p = (3/6, 3/6, 0)、Pe = 1/2、κ = (2/3 - 1/2) / (1/2) = 1/3
	k, ok := FleissKappa([][]int{{2, 0, 0}, {0, 2, 0}, {1, 1, 0}})
	if !ok || math.Abs(k-1.0/3) > 1e-9 {
		t.Fatalf("κ = %v, %v; 1/3 を期待", k, ok)
	}
	if k, ok := FleissKappa([][]int{{3, 0, 0}, {3, 0, 0}}); !ok || k != 1 {
		t.Fatalf("全員がすべて同じ分類のとき κ = %v, %v; 1 を期待", k, ok)
	}
	if _, ok := FleissKappa([][]int{{2, 0, 0}, {1, 0, 0}}); ok {
		t.Fatal("評価者の数がそろわないのに計算した")
	}
	if _, ok := FleissKappa(nil); ok {
		t.Fatal("項目がないのに計算した")
	}
}

func TestModal(t *testing.T) {
	v, s := Modal([]Verdict{Hold, Reject, Reject})
	if v != Reject || math.Abs(s-2.0/3) > 1e-9 {
		t.Fatalf("Modal = %v, %v", v, s)
	}
	if v, _ := Modal([]Verdict{Hold, Adopt}); v != Adopt {
		t.Fatalf("同数のとき %v; Verdicts の順で先の adopt を期待", v)
	}
}

func TestDoneRetriesErrors(t *testing.T) {
	rs := []Result{
		{Case: "c01", Condition: "none", Model: "m", Trial: 1, Verdict: Adopt},
		{Case: "c02", Condition: "none", Model: "m", Trial: 1, Error: "x"},
	}
	d := Done(rs)
	if !d[Key("c01", "none", "m", 1)] || d[Key("c02", "none", "m", 1)] {
		t.Fatalf("Done = %v", d)
	}
}

func TestLoadCasesRejectsDuplicates(t *testing.T) {
	p := filepath.Join(t.TempDir(), "cases.yaml")
	os.WriteFile(p, []byte("- {id: a, proposed_expected: adopt}\n- {id: a, proposed_expected: hold}\n"), 0o644)
	if _, err := LoadCases(p); err == nil {
		t.Fatal("重複した ID を受け付けた")
	}
	os.WriteFile(p, []byte("- {id: a, proposed_expected: adopt, owner_expect: hold}\n"), 0o644)
	if _, err := LoadCases(p); err == nil {
		t.Fatal("書き間違えた項目の名前を受け付けた")
	}
}

func TestRepositoryCasesLoadAndBuildPrompts(t *testing.T) {
	cs, err := LoadCases("../../cases.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 20 {
		t.Fatalf("例の数 %d", len(cs))
	}
	for _, cond := range Conditions {
		crit, err := Criteria("../../definitions", cond)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range cs {
			p, err := Prompt("../../cases", c, crit)
			if err != nil {
				t.Fatalf("%s/%s: %v", c.ID, cond, err)
			}
			if (cond == "none" || cond == "skill") == strings.Contains(p, "## 判断の基準") {
				t.Fatalf("%s/%s: 基準の有無が条件と合わない", c.ID, cond)
			}
			// 期待する判断の案や理由と、概念の例に書いた判定をプロンプトに漏らさない
			if strings.Contains(p, "判定 adopt") || strings.Contains(p, "判定 reject") || strings.Contains(p, "owner_") {
				t.Fatalf("%s/%s: 持ち主の判定がプロンプトに入っている", c.ID, cond)
			}
			// 数文字の理由はコードの断片と偶然一致するので調べない
			leaks := func(r string) bool { return len([]rune(r)) >= 6 && strings.Contains(p, r) }
			if leaks(c.ProposedReason) || leaks(c.OwnerReason) {
				t.Fatalf("%s/%s: 期待する判断の理由がプロンプトに入っている", c.ID, cond)
			}
		}
	}
}

func TestConceptsConditionAddsOwnerDefinitions(t *testing.T) {
	for cond, withQDL := range map[string]bool{"concepts": false, "qdl+concepts": true, "skill+concepts": false} {
		crit, err := Criteria("../../definitions", cond)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"ドメインモデリング", "制約の漏洩", "過剰", "適用する場面"} {
			if !strings.Contains(crit, want) {
				t.Fatalf("%s の基準に %q がない", cond, want)
			}
		}
		if strings.Contains(crit, "code_reuse") != withQDL {
			t.Fatalf("%s の基準に qdl.yaml を含むかが違う", cond)
		}
	}
	p := filepath.Join(t.TempDir(), "concepts.yaml")
	os.WriteFile(p, []byte("- {id: x, name: X, definition: \"\"}\n"), 0o644)
	if _, err := LoadConcepts(p); err == nil {
		t.Fatal("定義が空の概念を受け付けた")
	}
}
