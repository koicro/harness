package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func task(t *testing.T) string {
	t.Helper()
	text, err := LoadTask()
	if err != nil {
		t.Fatal(err)
	}
	return text
}

// 群の依頼文は共通の前半を持ち、違いは後半の指示だけである。
func TestFinishPromptsDifferOnlyInTheArmInstruction(t *testing.T) {
	text := task(t)
	common, err := FinishPrompt("baseline", text, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, arm := range Arms {
		prompt, err := FinishPrompt(arm, text, "1. 保存の場所が分からない")
		if err != nil {
			t.Fatal(arm, err)
		}
		if !strings.HasPrefix(prompt, common) {
			t.Errorf("%s は共通の前半で始まらない", arm)
		}
		if got := strings.Contains(prompt, "board-capture"); got != UsesCapture(arm) {
			t.Errorf("%s: board-capture への言及 %v", arm, got)
		}
		if got := strings.Contains(prompt, Rubric); got != (arm == "self") {
			t.Errorf("%s: 観点を渡すか %v", arm, got)
		}
	}
	if _, err := FinishPrompt("independent", text, " "); err == nil {
		t.Error("指摘のない independent を受け付けた")
	}
	if _, err := FinishPrompt("unknown", text, ""); err == nil {
		t.Error("知らない群を受け付けた")
	}
}

// 評価者には目的と観点だけを渡し、自動操作用の data-testid は渡さない。
func TestEvaluatorPromptHasGoalAndRubricOnly(t *testing.T) {
	prompt := EvaluatorPrompt(task(t))
	if strings.Contains(prompt, "data-testid") {
		t.Error("評価者に data-testid の段落を渡した")
	}
	for _, want := range []string{Rubric, "Google Keep 風", "空白だけのタイトル"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("評価者の依頼に %q がない", want)
		}
	}
}

func TestDigestChangesWithTask(t *testing.T) {
	text := task(t)
	if Digest(text) == Digest(text+"。") {
		t.Error("依頼を変えてもハッシュが変わらない")
	}
	if len(Digest(text)) != 16 {
		t.Error("ハッシュの長さ")
	}
}

func TestToolUseSeparatesDeniedImageReads(t *testing.T) {
	lines := []string{
		`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"a","name":"Read","input":{"file_path":"/w/shots/01-empty-desktop.png"}}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"b","name":"Read","input":{"file_path":"/w/x.PNG"}}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"c","name":"Read","input":{"file_path":"/w/index.html"}}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"d","name":"Bash","input":{"command":"board-capture"}}]}}`,
		`not json`,
		`{"type":"result","permission_denials":[{"tool_name":"Read","tool_use_id":"b"}]}`,
	}
	m := ToolUse(lines)
	for key, want := range map[string]int{"images_read": 1, "image_read_attempts": 2, "capture_calls": 1} {
		if got := value(m, key); got != want {
			t.Errorf("%s = %v, want %d", key, got, want)
		}
	}
}

func TestSignTest(t *testing.T) {
	for _, c := range []struct {
		wins, losses int
		one          bool
		want         float64
	}{
		{5, 0, true, 1.0 / 32}, {0, 0, true, 1}, {3, 3, false, 1}, {6, 1, true, 8.0 / 128}, {1, 6, false, 16.0 / 128},
	} {
		if got := SignTest(c.wins, c.losses, c.one); math.Abs(got-c.want) > 1e-12 {
			t.Errorf("SignTest(%d, %d, %v) = %v, want %v", c.wins, c.losses, c.one, got, c.want)
		}
	}
}

func records(trials ...int) []Record {
	var rs []Record
	for _, trial := range trials {
		rs = append(rs, Record{Trial: trial, Arm: "start", Functional: "pass", Digest: "d"})
		rs = append(rs, Record{Trial: trial, Arm: "baseline", Functional: "pass", Digest: "d", Cost: 1})
		rs = append(rs, Record{Trial: trial, Arm: "capture", Functional: "pass", Digest: "d", CaptureCalls: 1})
		rs = append(rs, Record{Trial: trial, Arm: "self", Functional: "fail", Digest: "d", CaptureCalls: 2, ImagesRead: 14})
		rs = append(rs, Record{Trial: trial, Arm: "independent", Functional: "pass", Digest: "d", EvaluatorCost: 0.5, Cost: 1})
	}
	return rs
}

func TestCompleteTrialsDropsTrialsWithAFailedArm(t *testing.T) {
	rs := records(1, 2, 3)
	rs = append(rs, Record{Trial: 2, Arm: "self", Error: "boom"}) // 走らせ直しで後の記録が使われる
	rs = append(rs, Record{Trial: 4, Arm: "start"})
	path := filepath.Join(t.TempDir(), "r.jsonl")
	var lines []string
	for _, r := range rs {
		data, _ := json.Marshal(r)
		lines = append(lines, string(data))
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadRecords([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	if got := CompleteTrials(loaded); len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Errorf("complete trials %v", got)
	}
}

func TestSummarize(t *testing.T) {
	key := map[int]map[string]string{
		1: {"W": "self", "X": "baseline", "Y": "capture", "Z": "independent"},
		2: {"W": "baseline", "X": "self", "Y": "independent", "Z": "capture"},
	}
	judgments, err := LoadJudgments(strings.NewReader("trial\tlabel\trank\tproblem\n" +
		"1\tW\t1\tなし\n1\tX\t3\tx\n1\tY\t3\tx\n1\tZ\t2\tx\n" +
		"2\tW\t4\tx\n2\tX\t2\tx\n2\tY\t1\tx\n2\tZ\t3\tx\n"))
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	if err := Summarize(&b, records(1, 2), key, judgments); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{
		"| self | 1.50 | 0/2 |",
		"| baseline | 3.50 | 2/2 |",
		"| independent | 1.50 | 2/2 | 0 | 0 | 0 | 0.0 | 0.0 | 0 | 1.50 |",
		"| H1 画面を自分で見ると、見ないより良くなる | self と baseline | 2 | 0 | 0 | 0.250（片側） |",
		"| H3 コードを知らない評価者が見ると、自分で見るより良くなる | independent と self | 1 | 0 | 1 |",
		"| H4 撮る手順だけでは変わらない（差がないことを期待） | capture と baseline | 1 | 1 | 0 | 1.000（両側） |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("出力に %q がない:\n%s", want, out)
		}
	}
	delete(judgments[2], "Z")
	if err := Summarize(&b, records(1, 2), key, judgments); err == nil || !strings.Contains(err.Error(), "trial-2 の Z") {
		t.Errorf("欠けた順位を見逃した: %v", err)
	}
	if _, err := LoadJudgments(strings.NewReader("h\n1\tW\t\t\n")); err == nil {
		t.Error("空の順位を受け付けた")
	}
}

func TestViolates(t *testing.T) {
	for _, c := range []struct {
		r    Record
		want bool
	}{
		{Record{Arm: "self", ImagesRead: 3, CaptureCalls: 1}, false},
		{Record{Arm: "self", CaptureCalls: 1}, true},
		{Record{Arm: "capture", CaptureCalls: 1}, false},
		{Record{Arm: "capture", CaptureCalls: 1, ImagesRead: 1}, true},
		{Record{Arm: "capture"}, true},
		{Record{Arm: "baseline", ImagesRead: 1}, true},
		{Record{Arm: "independent"}, false},
	} {
		if got := Violates(c.r); got != c.want {
			t.Errorf("Violates(%+v) = %v", c.r, got)
		}
	}
}

func TestExport(t *testing.T) {
	runs, out := t.TempDir(), filepath.Join(t.TempDir(), "out")
	for _, arm := range append([]string{"start"}, Arms...) {
		dir := filepath.Join(runs, "trial-1", arm, "final-shots")
		if arm == "start" {
			dir = filepath.Join(runs, "trial-1", "start", "shots")
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"01-empty-desktop.png", "capture.json"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(arm), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	data, _ := json.Marshal(records(1))
	var lines []string
	var rs []Record
	json.Unmarshal(data, &rs)
	for _, r := range rs {
		line, _ := json.Marshal(r)
		lines = append(lines, string(line))
	}
	input := filepath.Join(runs, "r.jsonl")
	os.WriteFile(input, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	if err := exportCommand([]string{"--inputs", input, "--runs", runs, "--dir", out, "--seed", "3"}); err != nil {
		t.Fatal(err)
	}
	key, err := LoadKey(filepath.Join(out, "key.json"))
	if err != nil {
		t.Fatal(err)
	}
	var arms []string
	for label, arm := range key[1] {
		arms = append(arms, arm)
		got, err := os.ReadFile(filepath.Join(out, "trial-1", label, "01-empty-desktop.png"))
		if err != nil || string(got) != arm {
			t.Errorf("%s の画像が %s のものでない: %q %v", label, arm, got, err)
		}
		if _, err := os.Stat(filepath.Join(out, "trial-1", label, "capture.json")); err == nil {
			t.Error("計測を判定者に渡した")
		}
	}
	sort.Strings(arms)
	if strings.Join(arms, ",") != "baseline,capture,independent,self" {
		t.Errorf("key の群 %v", arms)
	}
	tsv, _ := os.ReadFile(filepath.Join(out, "judgments.tsv"))
	if strings.Count(string(tsv), "\n") != 1+len(Arms) {
		t.Errorf("judgments.tsv:\n%s", tsv)
	}
	if err := exportCommand([]string{"--inputs", input, "--runs", runs, "--dir", out}); err == nil {
		t.Error("空でない書き出し先に書いた")
	}
}

// 公開操作の検査に合格した提出物は、筋書きのすべての状態を失敗なしに撮れる。
// data-testid のないページでは、操作の失敗を記録しつつ、すべての状態を撮る。
func TestCapture(t *testing.T) {
	if findChrome() == "" {
		t.Skip("Chrome がない")
	}
	want := len(States) * len(Viewports)
	result, err := CaptureWorkspace(filepath.Join(Evaluation(), "task_board", "harness", "original"), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Shots) != want || len(result.Errors) > 0 {
		t.Errorf("%d/%d 枚、失敗 %v", len(result.Shots), want, result.Errors)
	}
	blank := t.TempDir()
	os.WriteFile(filepath.Join(blank, "index.html"), []byte("<!doctype html><p>empty</p>"), 0o644)
	out := t.TempDir()
	result, err = CaptureWorkspace(blank, out)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Shots) != want || len(result.Errors) == 0 {
		t.Errorf("空のページ: %d/%d 枚、失敗 %d", len(result.Shots), want, len(result.Errors))
	}
	for _, name := range []string{"states.md", "capture.json", "06-archive-mobile.png"} {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Error(err)
		}
	}
}
