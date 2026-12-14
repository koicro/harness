package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Task は tasks/<名前>/task.json の内容。
type Task struct {
	Skill    string  `json:"skill"`
	Language string  `json:"language"`
	Prompt   string  `json:"prompt"`
	Checks   []Check `json:"checks"`
	// Visible は用意したテストの作業前の結果。空は成功、"fail" は失敗、"flaky" は成功と失敗が入れ替わる。
	Visible string `json:"visible,omitempty"`
}

// Check は採点項目の1つ。Type ごとに使う欄が違う。
type Check struct {
	Type     string   `json:"type"`
	Module   string   `json:"module,omitempty"`   // hidden_tests（Python）: unittest のモジュール名
	Expected string   `json:"expected,omitempty"` // verdict: 期待する判定
	Rubric   string   `json:"rubric,omitempty"`   // judge: 採点基準のファイル
	Items    []string `json:"items,omitempty"`    // judge: 採点項目
	Allowed  []string `json:"allowed,omitempty"`  // changed_only: 変更してよいパス（path.Match の形）
	// hidden_tests: 作業前の状態でも成功する（既存の振る舞いを守れたかを見る）なら true
	PassesBefore bool `json:"passes_before,omitempty"`
}

// LegacyPythonTasks は Go に統一する前からある Python の課題。新しい課題は Go で書く。
// 既存の結果と比べられるよう、これらは書き換えずに残す。
var LegacyPythonTasks = map[string]bool{
	"billing-total": true, "paging-bug": true, "review-rename": true, "review-stock": true,
	"search-limit": true, "snow-alert": true, "test-order": true, "waitlist-design": true,
}

// ForeignSourceSuffixes は Go の課題で使ってはいけない、Go 以外の言語のソースの拡張子。
var ForeignSourceSuffixes = map[string]bool{
	".py": true, ".pyi": true, ".rs": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true,
	".mjs": true, ".cjs": true, ".rb": true, ".java": true, ".kt": true, ".kts": true, ".scala": true,
	".c": true, ".h": true, ".cc": true, ".cpp": true, ".hpp": true, ".cs": true, ".swift": true,
	".php": true, ".pl": true, ".lua": true, ".ex": true, ".exs": true, ".zig": true, ".sh": true,
}

func taskDir(task string) string { return filepath.Join(Tasks, task) }

// Load は課題を読み、Language を補う（Python の既存課題は "python"）。
func Load(task string) (Task, error) {
	var t Task
	data, err := os.ReadFile(filepath.Join(taskDir(task), "task.json"))
	if err != nil {
		return t, err
	}
	if err := json.Unmarshal(data, &t); err != nil {
		return t, fmt.Errorf("%s/task.json: %w", task, err)
	}
	if t.Language == "" && LegacyPythonTasks[task] {
		t.Language = "python"
	}
	return t, nil
}

func mustLoad(task string) Task {
	t, err := Load(task)
	if err != nil {
		panic(err)
	}
	return t
}

// ListTasks は課題の名前を名前順に返す。
func ListTasks() ([]string, error) {
	entries, err := os.ReadDir(Tasks)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

// Validate は課題が言語の規則に合うかを確かめる。
// 既存の Python 課題以外は Go で書き、workspace に go.mod を置き、隠しテストは *_test.go にする。
func Validate(task string) error {
	t, err := Load(task)
	if err != nil {
		return err
	}
	if LegacyPythonTasks[task] {
		if t.Language != "python" {
			return fmt.Errorf("既存の Python 課題の language は python のまま: %q", t.Language)
		}
		return nil
	}
	if t.Visible != "" && t.Visible != "fail" && t.Visible != "flaky" {
		return fmt.Errorf(`visible は "fail" か "flaky": %q`, t.Visible)
	}
	if t.Language != "go" {
		return fmt.Errorf(`新しい課題は Go で書き、task.json に "language": "go" を指定する（現在: %q）`, t.Language)
	}
	dir := taskDir(task)
	if _, err := os.Stat(filepath.Join(dir, "workspace", "go.mod")); err != nil {
		return errors.New("Go の課題は workspace/go.mod を置く")
	}
	for _, c := range t.Checks {
		switch c.Type {
		case "hidden_tests":
			if c.Module != "" {
				return errors.New("Go の hidden_tests に module は指定しない（go test ./... で実行する）")
			}
		case "changed_only":
			if len(c.Allowed) == 0 {
				return errors.New("changed_only には allowed を指定する")
			}
		case "regression_test", "no_tracked_changes", "verdict", "judge":
		default:
			return fmt.Errorf("未知の採点項目: %q", c.Type)
		}
	}
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		if ForeignSourceSuffixes[filepath.Ext(path)] {
			return fmt.Errorf("Go の課題に Go 以外のソースがある: %s", rel)
		}
		if strings.HasPrefix(rel, "hidden"+string(filepath.Separator)) && !strings.HasSuffix(path, "_test.go") {
			return fmt.Errorf("隠しテストは *_test.go にする: %s", rel)
		}
		return nil
	})
}

// ChecksFor は採点項目を返す。Go の課題には、Go 以外のソースを足していないかの検査（go_only）を加える。
func ChecksFor(t Task) []Check {
	checks := append([]Check(nil), t.Checks...)
	if t.Language == "go" {
		checks = append(checks, Check{Type: "go_only"})
	}
	return checks
}

// Prepare は課題の workspace を git リポジトリとして用意する。change/ があれば2つ目のコミットにする。
func Prepare(task, target string) {
	if _, err := os.Stat(target); err == nil {
		panic(fmt.Sprintf("%s already exists", target))
	}
	if err := CopyTree(filepath.Join(taskDir(task), "workspace"), target); err != nil {
		panic(err)
	}
	for _, command := range [][]string{
		{"git", "init", "-q"}, {"git", "config", "user.email", "eval@example.com"},
		{"git", "config", "user.name", "eval"}, {"git", "add", "-A"},
		{"git", "commit", "-q", "-m", "base"},
	} {
		mustSh(command, target)
	}
	change := filepath.Join(taskDir(task), "change")
	if _, err := os.Stat(change); err == nil {
		if err := CopyTree(change, target); err != nil {
			panic(err)
		}
		mustSh([]string{"git", "add", "-A"}, target)
		mustSh([]string{"git", "commit", "-q", "-m", "change"}, target)
	}
}
