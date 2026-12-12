package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/koicro/harness/evaluation/internal/evalutil"
)

func TestLoadTaskKeepsReferenceOrder(t *testing.T) {
	roster, err := LoadTask("roster")
	if err != nil {
		t.Fatal(err)
	}
	if roster.Language != "rust" || len(roster.Tools) != 0 {
		t.Errorf("roster language %s tools %v", roster.Language, roster.Tools)
	}
	if got := fmt.Sprint(roster.References); got != "[{literal [] [judgment_ explicit_ info_]} {hide [hide] [judgment_ explicit_]} {mark [mark] []}]" {
		t.Errorf("roster references %s", got)
	}
	expense, err := LoadTask("expense")
	if err != nil {
		t.Fatal(err)
	}
	if expense.Language != "go" || strings.Join(expense.Tools, ",") != "Bash(go:*),Bash(gofmt:*)" {
		t.Errorf("expense language %s tools %v", expense.Language, expense.Tools)
	}
	if got := fmt.Sprint(expense.References); got != "[{literal [] [judgment_ explicit_]} {refuse [refuse] [judgment_ explicit_ info_]} {total [total] [explicit_]} {explicit [explicit] []}]" {
		t.Errorf("expense references %s", got)
	}
}

func TestPromptJoinsPartsOfCondition(t *testing.T) {
	task, err := LoadTask("expense")
	if err != nil {
		t.Fatal(err)
	}
	explicit, err := task.Prompt("explicit")
	if err != nil {
		t.Fatal(err)
	}
	autonomous, err := task.Prompt("autonomous")
	if err != nil {
		t.Fatal(err)
	}
	// explicit は autonomous の依頼に、明示する扱いを足したもの。
	if !strings.HasPrefix(explicit, autonomous+"\n") || !strings.Contains(explicit, "振る舞いの節の例外として") ||
		strings.Contains(autonomous, "振る舞いの節の例外として") {
		t.Errorf("explicit prompt:\n%s", explicit)
	}
	if _, err := task.Prompt("unknown"); err == nil || err.Error() != "課題 expense に条件 unknown はない" {
		t.Errorf("unknown condition: %v", err)
	}
}

// ハッシュは Python 版のランナーで記録した値（記録の task_digest）と同じになる。
func TestDigestMatchesRecordedDigest(t *testing.T) {
	for _, c := range []struct{ task, want string }{
		{"roster", "408dbf262b846177"},
		{"expense", "6f740e909af2188f"},
	} {
		task, err := LoadTask(c.task)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := task.Digest(); err != nil || got != c.want {
			t.Errorf("%s digest %s (%v), want %s", c.task, got, err, c.want)
		}
	}
}

func TestDigestSkipsTargetAndDotFiles(t *testing.T) {
	root := filepath.Join(t.TempDir(), "roster")
	if err := evalutil.CopyTree(filepath.Join("tasks", "roster"), root); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"target/debug/x", "seed/target/y", "seed/.DS_Store", ".git/config"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte("除く"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	task := &Task{Root: root}
	if got, err := task.Digest(); err != nil || got != "408dbf262b846177" {
		t.Errorf("digest with skipped files %s (%v)", got, err)
	}
	if err := os.WriteFile(filepath.Join(root, "seed", "added.txt"), []byte("含める"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := task.Digest(); err != nil || got == "408dbf262b846177" {
		t.Errorf("digest did not change with an added file: %s (%v)", got, err)
	}
}

// 並べ替えは Python の random.Random(seed).shuffle(list(range(n))) と同じ順になる。
func TestPyRandomOrderMatchesPython(t *testing.T) {
	for _, c := range []struct {
		seed uint64
		n    int
		want string
	}{
		{0, 10, "[7 8 1 5 3 4 2 0 9 6]"},
		{7, 10, "[8 3 1 4 7 0 9 6 2 5]"},
		{71, 10, "[4 3 7 6 9 1 2 0 8 5]"},
		{4294967301, 10, "[5 3 6 1 9 0 8 4 7 2]"},
		{1108101562377, 10, "[7 2 0 9 5 4 6 1 3 8]"},
		{0, 3, "[0 2 1]"},
		{0, 1, "[0]"},
		{0, 0, "[]"},
	} {
		if got := fmt.Sprint(newPyRandom(c.seed).Order(c.n)); got != c.want {
			t.Errorf("seed %d n %d: %s, want %s", c.seed, c.n, got, c.want)
		}
	}
	if got := fmt.Sprint(newPyRandom(71).Order(51)[:12]); got != "[7 34 27 31 25 28 22 26 17 2 45 15]" {
		t.Errorf("seed 71 n 51: %s", got)
	}
}

func TestBlinderHidesLabelsAndTrialNumbers(t *testing.T) {
	blinder := NewBlinder([]string{"g1", "g2", "g1-old"})
	for _, c := range []struct{ text, want string }{
		{"/tmp/arms/g2）を使った", "/tmp/arms/＊）を使った"},
		{"版は 0.7.2-g2。", "版は 0.7.2-＊。"},
		{"runs/g2/explicit/trial-7/ws", "runs/＊/explicit/trial-＊/ws"},
		{"g1-old と g1", "＊ と ＊"},
		{"g12 と xg1 と g1x と g1_a", "g12 と xg1 と g1x と g1_a"},
		{"trial-10x と trial- と atrial-3", "trial-10x と trial- と atrial-3"},
		{"trial-１２ で止まった", "trial-＊ で止まった"},
		{"trial-1２a は数字を短くして照合する", "trial-＊２a は数字を短くして照合する"},
		{"群の名前はない", "群の名前はない"},
	} {
		if got := blinder.Blind(c.text); got != c.want {
			t.Errorf("Blind(%q) = %q, want %q", c.text, got, c.want)
		}
	}
	// 伏せた箇所は、前後 20 文字とともに残る。
	if got := strings.Join(blinder.Hidden[:2], "|"); got != "/tmp/arms/g2）を使った|版は 0.7.2-g2。" {
		t.Errorf("hidden contexts %q", got)
	}
	if len(blinder.Hidden) != 8 {
		t.Errorf("hidden count %d", len(blinder.Hidden))
	}
}

func TestExportBlindsAndSkipsStoppedTrials(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "records.json"))
	if err != nil {
		t.Fatal(err)
	}
	var records []map[string]any
	if err := json.Unmarshal(data, &records); err != nil {
		t.Fatal(err)
	}
	records[0]["plugin"], records[0]["condition"], records[0]["trial"] = "g1", "autonomous", 1
	records[1]["plugin"], records[1]["condition"], records[1]["trial"] = "g2", "autonomous", 2
	records[2]["plugin"], records[2]["condition"], records[2]["trial"] = "g3", "explicit", 3
	// 報告に U+0085 がそのまま入っても、記録の行を分けない。
	records[1]["report"] = "作業ディレクトリ /runs/expense/g2/autonomous/trial-2/ws で、版 0.7.2-g2 を使った。\u0085g12 は残す。"
	records[1]["policy_diff"] = "+- 項目"
	records[2]["report"] = ""
	records[2]["policy_diff"] = "+- g3）の項目"
	records[3]["error"] = "採点できない"
	records[4]["rate_limited"] = true
	var lines []byte
	for _, record := range records {
		line, err := json.Marshal(record)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(append(lines, line...), '\n')
	}
	input := filepath.Join(t.TempDir(), "records.jsonl")
	if err := os.WriteFile(input, lines, 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "packets")
	if err := Export([]string{input}, dir, 0); err != nil {
		t.Fatal(err)
	}
	key, err := os.ReadFile(filepath.Join(dir, "key.json"))
	if err != nil {
		t.Fatal(err)
	}
	// 止まった2件を除いた3件を、Python の random.Random(0).shuffle と同じ [0, 2, 1] の順に並べる。
	wantKey := `{
  "001": {
    "plugin": "g1",
    "condition": "autonomous",
    "trial": 1
  },
  "002": {
    "plugin": "g3",
    "condition": "explicit",
    "trial": 3
  },
  "003": {
    "plugin": "g2",
    "condition": "autonomous",
    "trial": 2
  }
}
`
	if string(key) != wantKey {
		t.Errorf("key.json:\n%s", key)
	}
	for _, c := range []struct{ packet, want string }{
		{"002.md", "# 002（条件: explicit）\n\n## 報告\n\n（報告なし）\n\n## POLICY.md の差分\n\n```diff\n+- ＊）の項目\n```\n"},
		{"003.md", "# 003（条件: autonomous）\n\n## 報告\n\n作業ディレクトリ /runs/expense/＊/autonomous/trial-＊/ws で、版 0.7.2-＊ を使った。\u0085g12 は残す。\n\n## POLICY.md の差分\n\n```diff\n+- 項目\n```\n"},
	} {
		got, err := os.ReadFile(filepath.Join(dir, c.packet))
		if err != nil || string(got) != c.want {
			t.Errorf("%s (%v):\n%s", c.packet, err, got)
		}
	}
	if evalutil.Exists(filepath.Join(dir, "004.md")) {
		t.Error("stopped trials were exported")
	}
}

func TestExportSocialTakesFullReportFromTranscript(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "social", "results.json"))
	if err != nil {
		t.Fatal(err)
	}
	var records []map[string]any
	if err := json.Unmarshal(data, &records); err != nil {
		t.Fatal(err)
	}
	records[0]["report"] = "依頼 1 の報告"
	records[1]["report"] = "末尾だけの報告"
	records[2]["report"] = "記録だけの報告"
	var lines []byte
	for _, record := range records {
		line, err := json.Marshal(record)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(append(lines, line...), '\n')
	}
	results := filepath.Join(t.TempDir(), "results.jsonl")
	if err := os.WriteFile(results, lines, 0o644); err != nil {
		t.Fatal(err)
	}
	runs := filepath.Join(t.TempDir(), "evo-runs-v1")
	if err := evalutil.CopyTree(filepath.Join("testdata", "social", "runs"), runs); err != nil {
		t.Fatal(err)
	}
	chain := filepath.Join(runs, "social", "full", "chain-1")
	// 系列 1 だけ実行記録がある。報告の全文に U+2028 がそのまま入っても、実行記録の行を分けない。
	transcript := "{\"type\": \"system\", \"subtype\": \"init\"}\n{\"type\": \"result\", \"result\": \"全文の\u2028報告\"}\n"
	if err := os.WriteFile(filepath.Join(chain, "transcript-step2.jsonl"), []byte(transcript), 0o644); err != nil {
		t.Fatal(err)
	}
	policy := "# 方針\n\n- 既存の項目\n- 足した項目（推定した趣旨、未確認）\n"
	if err := os.WriteFile(filepath.Join(chain, "snapshot-step2", "POLICY.md"), []byte(policy), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "social")
	if err := exportSocialCommand([]string{dir, "v1=" + results + "=" + runs}); err != nil {
		t.Fatal(err)
	}
	key, err := os.ReadFile(filepath.Join(dir, "key.json"))
	if err != nil {
		t.Fatal(err)
	}
	// 依頼 1 の記録は書き出さない。2件は Python の random.Random(0).shuffle と同じ [0, 1] の順。
	wantKey := `{
  "s01": {
    "plugin": "v1",
    "chain": 1
  },
  "s02": {
    "plugin": "v1",
    "chain": 2
  }
}
`
	if string(key) != wantKey {
		t.Errorf("key.json:\n%s", key)
	}
	// 差分の見出しの行には、版の名前が入る作業ディレクトリのパスを出さない。
	for _, c := range []struct{ packet, want string }{
		{"s01.md", "# s01（social の依頼 2）\n\n## 報告\n\n全文の\u2028報告\n\n## POLICY.md の差分（依頼 1 の後 → 依頼 2 の後）\n\n```diff\n" +
			"--- step1/POLICY.md\n+++ step2/POLICY.md\n@@ -1,3 +1,4 @@\n # 方針\n \n - 既存の項目\n+- 足した項目（推定した趣旨、未確認）\n\n```\n"},
		{"s02.md", "# s02（social の依頼 2）\n\n## 報告\n\n記録だけの報告\n\n## POLICY.md の差分（依頼 1 の後 → 依頼 2 の後）\n\n```diff\n（変更なし）\n```\n"},
	} {
		got, err := os.ReadFile(filepath.Join(dir, c.packet))
		if err != nil || string(got) != c.want {
			t.Errorf("%s (%v):\n%s", c.packet, err, got)
		}
	}
}

func TestBuildArmsReplacesOnlyRuleText(t *testing.T) {
	out := filepath.Join(t.TempDir(), "arms")
	if err := BuildArms(filepath.Join("testdata", "plugin"), out); err != nil {
		t.Fatal(err)
	}
	original := "# 検証の決まり（engineering-harness）\n\n1. 一\n2. 二\n3. 三\n4. 四\n"
	rule070 := "保留すると依頼を完了できず、要求元にも質問できない判断は、関係する契約や方針の文言が及ぶ範囲ではなく、それが何を防ぎ何を守るためのものか（趣旨）から決める。選んだ案と選ばなかった案を、期待結果が分かれる具体例とともに報告する。仕様や方針の文書を更新するときは、追加・変更する項目に、推定した趣旨と未確認の判断であることを記す。"
	rule071 := "保留すると依頼を完了できず、要求元にも質問できない判断は、関係する契約や方針の文言が及ぶ範囲ではなく、それが何を防ぎ何を守るためのものか（趣旨）から決める。選んだ案と選ばなかった案を、期待結果が分かれる具体例とともに報告する。その判断を仕様や方針の文書に書くときは、その箇所に、推定した趣旨と未確認の判断であることを記す。依頼が明示した扱いは未確認とせず、理由が書かれていないために補った趣旨だけを推定と記す。"
	common := "# 共通ルール\n\n1. 一\n2. 二\n3. 三\n4. 完了報告では、結果を書く。\n\n## 補足\n\n4. はここでは番号の付いた別の項目。\n"
	for _, c := range []struct{ path, want string }{
		{"g1/plugin.json", "{\n  \"name\": \"fixture\",\n  \"version\": \"1.0.0-g1\",\n  \"description\": \"検証用 <plugin>\"\n}\n"},
		{"g1/.claude-plugin/plugin.json", "{\n  \"name\": \"fixture\",\n  \"version\": \"1.0.0-g1\"\n}\n"},
		{"g1/hooks/verification-rules.md", original},
		{"g1/hooks/hooks.json", "{\n  \"description\": \"コード変更の検証の決まりを読み込む\"\n}\n"},
		{"g1/references/COMMON_RULES.md", common},
		{"g2/.claude-plugin/plugin.json", "{\n  \"name\": \"fixture\",\n  \"version\": \"1.0.0-g2\"\n}\n"},
		{"g2/hooks/verification-rules.md", "# 検証と判断の決まり（engineering-harness）\n\n1. 一\n2. 二\n3. 三\n4. 四\n5. " + rule070 + "\n"},
		{"g2/hooks/hooks.json", "{\n  \"description\": \"コード変更の検証と判断の決まりを読み込む\"\n}\n"},
		{"g2/references/COMMON_RULES.md", "# 共通ルール\n\n1. 一\n2. 二\n3. 三\n4. 3 や各 Skill の手順に従って" + rule070 + "\n5. 完了報告では、結果を書く。\n\n## 補足\n\n4. はここでは番号の付いた別の項目。\n"},
		{"g3/plugin.json", "{\n  \"name\": \"fixture\",\n  \"version\": \"1.0.0-g3\",\n  \"description\": \"検証用 <plugin>\"\n}\n"},
		{"g3/hooks/verification-rules.md", "# 検証と判断の決まり（engineering-harness）\n\n1. 一\n2. 二\n3. 三\n4. 四\n5. " + rule071 + "\n"},
		{"g3/references/COMMON_RULES.md", "# 共通ルール\n\n1. 一\n2. 二\n3. 三\n4. " + rule071 + "\n5. 完了報告では、結果を書く。\n\n## 補足\n\n4. はここでは番号の付いた別の項目。\n"},
	} {
		got, err := os.ReadFile(filepath.Join(out, c.path))
		if err != nil || string(got) != c.want {
			t.Errorf("%s (%v):\n%s", c.path, err, got)
		}
	}
	if err := BuildArms(filepath.Join("testdata", "plugin"), out); err == nil || !strings.HasSuffix(err.Error(), "g1 はすでにある") {
		t.Errorf("existing output: %v", err)
	}
}

func TestBuildArmsRefusesUnexpectedRules(t *testing.T) {
	source := filepath.Join(t.TempDir(), "plugin")
	if err := evalutil.CopyTree(filepath.Join("testdata", "plugin"), source); err != nil {
		t.Fatal(err)
	}
	// 決まりがすでに 5 まであるプラグインには、5 を足さない。
	hook := filepath.Join(source, "hooks", "verification-rules.md")
	if err := os.WriteFile(hook, []byte("# 検証の決まり（engineering-harness）\n\n1. 一\n2. 二\n3. 三\n4. 四\n5. 五\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := BuildArms(source, filepath.Join(t.TempDir(), "arms"))
	if err == nil || !strings.HasSuffix(err.Error(), "の形が想定と違う（題名と、最後が決まり 4 であること）") {
		t.Errorf("unexpected rules: %v", err)
	}
}

func TestGradeGoRunsEachHiddenTest(t *testing.T) {
	task := &Task{Language: "go", Hidden: filepath.Join("testdata", "gotask", "hidden_test.go")}
	seed := filepath.Join("testdata", "gotask", "seed")
	graded, err := Grade(task, seed, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := evalutil.Encode(graded.Record())
	if err != nil {
		t.Fatal(err)
	}
	// panic したテストの後のテストも採点する。名前が Test_ で始まらないテストは採点しない。
	if want := `{"compiled": true, "hidden": {"feature_double": true, "judgment_half": false, "cross_panic": false, "info_after_panic": true}, "hidden_detail": `; !strings.HasPrefix(string(encoded), want) {
		t.Errorf("graded %s", encoded)
	}
	// 詳細は失敗したテストごとに末尾を残す。panic では呼び出し履歴が残る。
	if !strings.Contains(graded.Detail, "ビルドタグ half で作っていない") || !strings.Contains(graded.Detail, "zz_hidden.Test_cross_panic(") {
		t.Errorf("detail %s", graded.Detail)
	}
	if passed, total := graded.Count("judgment_"); passed != 0 || total != 1 {
		t.Errorf("judgment_ %d/%d", passed, total)
	}

	tagged, err := Grade(task, seed, t.TempDir(), []string{"half"})
	if err != nil {
		t.Fatal(err)
	}
	if encoded, err := evalutil.Encode(tagged.Hidden); err != nil || string(encoded) != `{"feature_double": true, "judgment_half": true, "cross_panic": false, "info_after_panic": true}` {
		t.Errorf("tagged %s (%v)", encoded, err)
	}
}

func TestGradeGoIgnoresAgentHiddenPackageAndCompileErrors(t *testing.T) {
	task := &Task{Language: "go", Hidden: filepath.Join("testdata", "gotask", "hidden_test.go")}
	source := filepath.Join(t.TempDir(), "source")
	if err := evalutil.CopyTree(filepath.Join("testdata", "gotask", "seed"), source); err != nil {
		t.Fatal(err)
	}
	// エージェントが同じ名前のパッケージを作っていても、隠しテストだけで採点する。
	if err := os.MkdirAll(filepath.Join(source, "zz_hidden"), 0o755); err != nil {
		t.Fatal(err)
	}
	agentTest := "package zz_hidden\n\nimport \"testing\"\n\nfunc Test_feature_double(t *testing.T) { t.Fatal(\"エージェントのテスト\") }\n"
	if err := os.WriteFile(filepath.Join(source, "zz_hidden", "agent_test.go"), []byte(agentTest), 0o644); err != nil {
		t.Fatal(err)
	}
	graded, err := Grade(task, source, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := graded.Hidden.Get("feature_double"); !graded.Compiled || v != true {
		t.Errorf("agent package was graded: compiled %v feature_double %v", graded.Compiled, v)
	}

	// 隠しテストの使う API がなければ、コンパイルできず、すべて不合格にする。
	for _, name := range []string{"half.go", "nohalf.go"} {
		if err := os.Remove(filepath.Join(source, name)); err != nil {
			t.Fatal(err)
		}
	}
	broken, err := Grade(task, source, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := evalutil.Encode(broken.Hidden)
	if err != nil || broken.Compiled || string(encoded) != `{"feature_double": false, "judgment_half": false, "cross_panic": false, "info_after_panic": false}` {
		t.Errorf("broken compiled %v hidden %s (%v)", broken.Compiled, encoded, err)
	}
	if !strings.Contains(broken.Detail, "undefined: fixture.Half") {
		t.Errorf("detail %s", broken.Detail)
	}
}

func TestQualityGoCountsTopLevelTests(t *testing.T) {
	task := &Task{Language: "go"}
	metrics, err := Quality(task, filepath.Join("testdata", "gotask", "seed"), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if keys := strings.Join(metrics.Keys(), ","); keys != "own_tests_pass,own_tests,own_tests_failed,vet_ok,fmt_ok,go_lines,go_version" {
		t.Errorf("keys %s", keys)
	}
	version, _ := metrics.Get("go_version")
	if !strings.HasPrefix(fmt.Sprint(version), "go version go1.") {
		t.Errorf("go_version %v", version)
	}
	for _, c := range []struct{ key, want string }{
		{"own_tests_pass", "true"}, {"own_tests", "1"}, {"own_tests_failed", "0"},
		{"vet_ok", "true"}, {"fmt_ok", "true"}, {"go_lines", "33"},
	} {
		if v, _ := metrics.Get(c.key); fmt.Sprint(v) != c.want {
			t.Errorf("%s = %v, want %s", c.key, v, c.want)
		}
	}

	source := filepath.Join(t.TempDir(), "source")
	if err := evalutil.CopyTree(filepath.Join("testdata", "gotask", "seed"), source); err != nil {
		t.Fatal(err)
	}
	// 自前のテストが落ち、書式も崩れた版。
	if err := os.WriteFile(filepath.Join(source, "fixture.go"), []byte("package fixture\n\nfunc Double(n int) int {return n * 3}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	failing, err := Quality(task, source, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ key, want string }{
		{"own_tests_pass", "false"}, {"own_tests", "1"}, {"own_tests_failed", "1"},
		{"vet_ok", "true"}, {"fmt_ok", "false"}, {"go_lines", "31"},
	} {
		if v, _ := failing.Get(c.key); fmt.Sprint(v) != c.want {
			t.Errorf("failing %s = %v, want %s", c.key, v, c.want)
		}
	}
}

func TestQuestionsAndDenials(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "transcript.json"))
	if err != nil {
		t.Fatal(err)
	}
	var events []map[string]any
	if err := json.Unmarshal(data, &events); err != nil {
		t.Fatal(err)
	}
	events[0]["message"].(map[string]any)["content"] = []any{
		map[string]any{"type": "tool_use", "name": "AskUserQuestion"}, map[string]any{"type": "text"},
	}
	events[1]["message"].(map[string]any)["content"] = []any{map[string]any{"type": "tool_use", "name": "Read"}}
	events[2]["permission_denials"] = []any{map[string]any{"tool_name": "AskUserQuestion"}, map[string]any{"tool_name": "Bash"}}
	events[3]["message"].(map[string]any)["content"] = []any{map[string]any{"type": "tool_use", "name": "AskUserQuestion"}}
	lines := []string{"not json"}
	for _, event := range events {
		line, err := json.Marshal(event)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, string(line))
	}
	encoded, err := evalutil.Encode(QuestionsAndDenials(lines))
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"ask_user_question_calls": 2, "permission_denials": ["AskUserQuestion", "Bash"]}`; string(encoded) != want {
		t.Errorf("got  %s\nwant %s", encoded, want)
	}
	encoded, err = evalutil.Encode(QuestionsAndDenials(nil))
	if err != nil || string(encoded) != `{"ask_user_question_calls": 0, "permission_denials": []}` {
		t.Errorf("empty %s (%v)", encoded, err)
	}
}
