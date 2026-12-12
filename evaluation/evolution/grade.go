package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/koicro/harness/evaluation/internal/evalutil"
)

var (
	testResult = regexp.MustCompile(`test result: \w+\. (\d+) passed; (\d+) failed`)
	testName   = regexp.MustCompile(`#\[test\]\s*fn (\w+)`)
	failedTest = regexp.MustCompile(`(?m)^    (\w+)$`)
	clippyWarn = regexp.MustCompile(`(?m)^[^\s].*: warning: `)
)

const cargoTimeout = 900 * time.Second

// cargoEnv は cargo に渡す環境変数。target_dir は1つのクレートの写しにだけ使う。
// 版の違うクレートで共有すると、写したソースの更新時刻が古いため cargo が別の版の成果物を
// 最新とみなし、違う版のコードを採点してしまう。
func cargoEnv(targetDir string, extra ...string) []string {
	return append([]string{"CARGO_TARGET_DIR=" + targetDir, "CARGO_TERM_COLOR=never"}, extra...)
}

// GradeCheck は採点項目1つの結果。gen_stepN は Name・Pass・Detail だけを持つ。
type GradeCheck struct {
	Name        string
	Pass        bool
	Hidden      bool // hidden_stepK の項目か
	Compiled    bool
	Passed      int
	Failed      int
	Tests       []string
	FailedTests []string
	Detail      string
}

// MarshalJSON は Python 版の記録と同じキーと順序で書き出す。
func (c GradeCheck) MarshalJSON() ([]byte, error) {
	m := evalutil.NewOrderedMap()
	m.Set("name", c.Name)
	m.Set("pass", c.Pass)
	if c.Hidden {
		m.Set("compiled", c.Compiled)
		m.Set("passed", c.Passed)
		m.Set("failed", c.Failed)
		m.Set("tests", nonNil(c.Tests))
		m.Set("failed_tests", nonNil(c.FailedTests))
	}
	m.Set("detail", c.Detail)
	return m.MarshalJSON()
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func cargo(args []string, dir string, env []string) evalutil.Result {
	r, err := evalutil.Sh(append([]string{"cargo"}, args...), dir, cargoTimeout, env...)
	if err != nil {
		panic(err)
	}
	if r.TimedOut {
		r.Code = -1
		r.Stderr += fmt.Sprintf("\ncargo %s timed out after %s\n", strings.Join(args, " "), cargoTimeout)
	}
	return r
}

// generateData は依頼 step までの版の公開 API で、移行テスト用のデータを作る。
func generateData(t *Task, snapshot string, step int, work string) (string, string, error) {
	crate := filepath.Join(work, fmt.Sprintf("gen%d", step))
	if err := copySource(snapshot, crate); err != nil {
		return "", "", err
	}
	example := fmt.Sprintf("zz_gen_step%d", step)
	if err := evalutil.CopyFile(filepath.Join(t.Hidden, fmt.Sprintf("gen_step%d.rs", step)),
		filepath.Join(crate, "examples", example+".rs")); err != nil {
		return "", "", err
	}
	data := filepath.Join(work, fmt.Sprintf("data_from_step%d.json", step))
	r := cargo([]string{"run", "-q", "--example", example, "--", data}, crate, cargoEnv(filepath.Join(crate, "target")))
	if r.Code != 0 || !evalutil.Exists(data) {
		return "", evalutil.Tail(r.Stdout+r.Stderr, 1500), nil
	}
	return data, "", nil
}

func sumCounts(output string) (passed, failed int, compiled bool) {
	for _, m := range testResult.FindAllStringSubmatch(output, -1) {
		p, _ := strconv.Atoi(m[1])
		f, _ := strconv.Atoi(m[2])
		passed += p
		failed += f
		compiled = true
	}
	return
}

// Grade は依頼 step の版を、依頼 1..step の隠しテストで採点する。
// snapshots[k] は依頼 k を終えた版のソース。
func Grade(t *Task, snapshots map[int]string, step int, work string) ([]GradeCheck, error) {
	if err := os.MkdirAll(work, 0o755); err != nil {
		return nil, err
	}
	env := append([]string(nil), t.Env...)
	var checks []GradeCheck
	for _, g := range t.Generators {
		if g.TestStep > step {
			continue
		}
		data, detail, err := generateData(t, snapshots[g.DataStep], g.DataStep, work)
		if err != nil {
			return nil, err
		}
		checks = append(checks, GradeCheck{Name: fmt.Sprintf("gen_step%d", g.DataStep), Pass: data != "", Detail: detail})
		if data != "" {
			env = append(env, fmt.Sprintf("DATA_FROM_STEP%d=%s", g.DataStep, data))
		}
	}
	crate := filepath.Join(work, "grade")
	if err := copySource(snapshots[step], crate); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(crate, "tests"), 0o755); err != nil {
		return nil, err
	}
	for k := 1; k <= step; k++ {
		source, err := os.ReadFile(filepath.Join(t.Hidden, fmt.Sprintf("hidden_step%d.rs", k)))
		if err != nil {
			return nil, err
		}
		name := fmt.Sprintf("zz_hidden_step%d", k)
		if err := os.WriteFile(filepath.Join(crate, "tests", name+".rs"), []byte(t.Prelude+string(source)), 0o644); err != nil {
			return nil, err
		}
		var names []string
		for _, m := range testName.FindAllStringSubmatch(string(source), -1) {
			names = append(names, m[1])
		}
		r := cargo([]string{"test", "-q", "--no-fail-fast", "--test", name}, crate,
			cargoEnv(filepath.Join(crate, "target"), env...))
		output := r.Stdout + r.Stderr
		passed, failed, compiled := sumCounts(output)
		// コンパイルできなければ、すべてのテストを失敗とみなす。
		failedTests := names
		if compiled {
			wanted := map[string]bool{}
			for _, n := range names {
				wanted[n] = true
			}
			seen := map[string]bool{}
			failedTests = []string{}
			for _, m := range failedTest.FindAllStringSubmatch(output, -1) {
				if wanted[m[1]] && !seen[m[1]] {
					seen[m[1]] = true
					failedTests = append(failedTests, m[1])
				}
			}
			sort.Strings(failedTests)
		}
		detail := ""
		if r.Code != 0 {
			detail = evalutil.Tail(output, 2500)
		}
		checks = append(checks, GradeCheck{
			Name: fmt.Sprintf("hidden_step%d", k), Pass: r.Code == 0, Hidden: true, Compiled: compiled,
			Passed: passed, Failed: failed, Tests: names, FailedTests: failedTests, Detail: detail,
		})
	}
	return checks, nil
}

// pyLineCount は Python の len(text.splitlines()) と同じ行数を返す。
func pyLineCount(text string) int {
	count := 0
	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		switch runes[i] {
		case '\r':
			if i+1 < len(runes) && runes[i+1] == '\n' {
				i++
			}
			count++
		case '\n', '\v', '\f', '\x1c', '\x1d', '\x1e', '\u0085', ' ', ' ':
			count++
		default:
			if i == len(runes)-1 {
				count++
			}
		}
	}
	return count
}

// Quality はエージェント自身のテスト、clippy の警告、書式、Rust の行数を測る。
func Quality(snapshot, work string) (*evalutil.OrderedMap, error) {
	crate := filepath.Join(work, "quality")
	if err := copySource(snapshot, crate); err != nil {
		return nil, err
	}
	env := cargoEnv(filepath.Join(crate, "target"))
	own := cargo([]string{"test", "-q", "--no-fail-fast"}, crate, env)
	passed, failed, _ := sumCounts(own.Stdout + own.Stderr)
	clippy := cargo([]string{"clippy", "--all-targets", "--message-format", "short"}, crate, env)
	fmtCheck := cargo([]string{"fmt", "--check"}, crate, nil)
	lines := 0
	err := filepath.WalkDir(crate, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".rs") {
			return err
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		lines += pyLineCount(string(text))
		return nil
	})
	if err != nil {
		return nil, err
	}
	m := evalutil.NewOrderedMap()
	m.Set("own_tests_pass", own.Code == 0)
	m.Set("own_tests", passed+failed)
	m.Set("clippy_ok", clippy.Code == 0)
	m.Set("clippy_warnings", len(clippyWarn.FindAllString(clippy.Stderr, -1)))
	m.Set("fmt_ok", fmtCheck.Code == 0)
	m.Set("rust_lines", lines)
	return m, nil
}

// SummarizeChecks は採点結果を記録の欄にまとめる。
func SummarizeChecks(checks []GradeCheck) *evalutil.OrderedMap {
	passed, failed, all := 0, 0, true
	for _, c := range checks {
		if c.Hidden {
			passed += c.Passed
			failed += c.Failed
		}
		all = all && c.Pass
	}
	m := evalutil.NewOrderedMap()
	m.Set("checks", checks)
	m.Set("hidden_passed", passed)
	m.Set("hidden_failed", failed)
	m.Set("pass", all)
	// テスト名の接頭辞ごと（social の feature_ と cross_）の集計。
	for _, prefix := range []string{"feature", "cross"} {
		total, failedCount := 0, 0
		for _, c := range checks {
			if !c.Hidden {
				continue
			}
			for _, name := range c.Tests {
				if strings.HasPrefix(name, prefix+"_") {
					total++
				}
			}
			for _, name := range c.FailedTests {
				if strings.HasPrefix(name, prefix+"_") {
					failedCount++
				}
			}
		}
		if total > 0 {
			m.Set(prefix+"_total", total)
			m.Set(prefix+"_failed", failedCount)
		}
	}
	return m
}

func checkMarks(checks []GradeCheck) string {
	marks := make([]string, len(checks))
	for i, c := range checks {
		mark := "x"
		if c.Pass {
			mark = "o"
		}
		marks[i] = strings.Replace(c.Name, "hidden_", "", 1) + "=" + mark
	}
	return strings.Join(marks, " ")
}
