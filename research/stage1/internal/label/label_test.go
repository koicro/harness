package label

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const sample = `# 先頭の注釈
#
# 説明

- id: a1
  axis: 軸
  context: |
    一行目
    二行目
  proposed_expected: adopt
  owner_expected: reject
  owner_reason: 古い理由
  extra: 未知の項目

# 次の例の注釈
- id: a2
  proposed_expected: hold
`

func TestApplyKeepsOtherText(t *testing.T) {
	out, err := Apply([]byte(sample), "a2", Label{Expected: "adopt", Reason: "一行目\n二行目", Tags: []string{"domain-modeling", "naming"}})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(sample, "  proposed_expected: hold\n", "  proposed_expected: hold\n  owner_expected: adopt\n  owner_reason: |-\n    一行目\n    二行目\n  owner_tags: [domain-modeling, naming]\n", 1)
	if string(out) != want {
		t.Fatalf("got\n%s\nwant\n%s", out, want)
	}
}

func TestApplyReplacesInPlace(t *testing.T) {
	out, err := Apply([]byte(sample), "a1", Label{Expected: "hold", Tags: []string{"x"}})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(sample, "  owner_expected: reject\n  owner_reason: 古い理由\n", "  owner_expected: hold\n  owner_tags: [x]\n", 1)
	if string(out) != want {
		t.Fatalf("got\n%s\nwant\n%s", out, want)
	}
	// 判断を消すと、持ち主の項目がなくなる
	out, err = Apply(out, "a1", Label{})
	if err != nil {
		t.Fatal(err)
	}
	want = strings.Replace(sample, "  owner_expected: reject\n  owner_reason: 古い理由\n", "", 1)
	if string(out) != want {
		t.Fatalf("got\n%s\nwant\n%s", out, want)
	}
}

func TestLoad(t *testing.T) {
	p := filepath.Join(t.TempDir(), "cases.yaml")
	os.WriteFile(p, []byte(sample), 0o644)
	items, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].ID != "a1" || items[0].Owner.Expected != "reject" || items[0].Owner.Reason != "古い理由" {
		t.Fatalf("items = %+v", items)
	}
	keys := []string{}
	for _, f := range items[0].Fields {
		keys = append(keys, f.Key)
	}
	if !reflect.DeepEqual(keys, []string{"axis", "context", "proposed_expected", "extra"}) {
		t.Fatalf("keys = %v", keys)
	}
	if err := Save(p, "a2", Label{Expected: "bogus"}); err == nil {
		t.Fatal("未知の判断を受け付けた")
	}
	if err := Save(p, "a2", Label{Expected: "reject", Tags: []string{" t ", "t", ""}}); err != nil {
		t.Fatal(err)
	}
	items, _ = Load(p)
	if !reflect.DeepEqual(items[1].Owner, Label{Expected: "reject", Tags: []string{"t"}}) {
		t.Fatalf("owner = %+v", items[1].Owner)
	}
}

// 実際の cases.yaml で、判断を変えずに書き直しても文面が変わらないことを確かめる
func TestApplyRoundTripRealCases(t *testing.T) {
	src, err := os.ReadFile("../../cases.yaml")
	if err != nil {
		t.Skip(err)
	}
	items, err := Load("../../cases.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range items {
		out, err := Apply(src, it.ID, it.Owner)
		if err != nil {
			t.Fatal(err)
		}
		if string(out) != string(src) {
			t.Fatalf("%s を書き直すと文面が変わった:\n%s", it.ID, out)
		}
	}
}

func TestDiff(t *testing.T) {
	rows := Diff([]string{"a", "b", "c", "d"}, []string{"a", "x", "c", "d", "e"})
	var kinds []string
	for _, r := range rows {
		kinds = append(kinds, r.Kind)
	}
	if !reflect.DeepEqual(kinds, []string{"same", "change", "same", "same", "add"}) {
		t.Fatalf("kinds = %v", kinds)
	}
	if rows[1].Left != "b" || rows[1].Right != "x" || rows[4].RNo != 5 || rows[4].LNo != 0 {
		t.Fatalf("rows = %+v", rows)
	}
}

func TestSides(t *testing.T) {
	d := t.TempDir()
	os.MkdirAll(filepath.Join(d, "before"), 0o755)
	os.MkdirAll(filepath.Join(d, "after", "sub"), 0o755)
	os.WriteFile(filepath.Join(d, "before", "a.go"), []byte("x\n"), 0o644)
	os.WriteFile(filepath.Join(d, "after", "a.go"), []byte("y\n"), 0o644)
	os.WriteFile(filepath.Join(d, "after", "sub", "b.go"), []byte("z\n"), 0o644)
	fs, err := Sides(d)
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 2 || fs[0].Path != "a.go" || fs[0].Status != "modified" || fs[1].Path != "sub/b.go" || fs[1].Status != "added" {
		t.Fatalf("files = %+v", fs)
	}
	if fs, err := Sides(filepath.Join(d, "missing")); err != nil || len(fs) != 0 {
		t.Fatalf("ディレクトリがないとき %v, %v", fs, err)
	}
}
