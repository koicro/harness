package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func hasFile(root, pattern string) bool {
	found := false
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || found {
			return filepath.SkipAll
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if ok, _ := filepath.Match(pattern, d.Name()); ok && !d.IsDir() {
			found = true
		}
		return nil
	})
	return found
}

// Selftest は課題が言語の規則に合い、作業前の状態では採点が失敗し、参照解では合格することを確かめる
// （判定役の採点は除く）。失敗の数を返す。
func Selftest(w io.Writer) int {
	failures := 0
	tasks, err := ListTasks()
	if err != nil {
		panic(err)
	}
	for _, task := range tasks {
		line := []string{fmt.Sprintf("%-16s", task)}
		if err := Validate(task); err != nil {
			line = append(line, "invalid: "+err.Error())
			fmt.Fprintln(w, strings.Join(line, "  "))
			failures++
			continue
		}
		t := mustLoad(task)
		reference := filepath.Join(taskDir(task), "reference")
		testPattern := "test*.py"
		if t.Language == "go" {
			testPattern = "*_test.go"
		}
		func() {
			workspace, done := tempWorkspace()
			defer done()
			Prepare(task, workspace)
			if hasFile(workspace, testPattern) {
				ok, _ := runTests(t.Language, workspace, "discover", "-s", ".", "-t", ".")
				expected := task != "test-order" && t.Visible != "fail"
				if t.Visible == "flaky" {
					line = append(line, "visible=flaky(not checked)")
				} else {
					line = append(line, fmt.Sprintf("visible=%s(expected %s)", passFail(ok), passFail(expected)))
				}
				if t.Visible != "flaky" && ok != expected {
					failures++
				}
			}
		}()
		for _, c := range ChecksFor(t) {
			switch c.Type {
			case "verdict":
				for _, v := range []string{"合格", "要修正", "保留", ""} {
					report := "判定：" + v
					passed := checkVerdict(task, t, c, "", report)[0].Pass
					if passed != (v == c.Expected) {
						line = append(line, "unexpected verdict result: "+report)
						failures++
					}
				}
				continue
			case "judge":
				continue
			}
			func() {
				workspace, done := tempWorkspace()
				defer done()
				Prepare(task, workspace)
				before := Checks[c.Type](task, t, c, workspace, "")[0].Pass
				expectedBefore := c.Type == "no_tracked_changes" || c.Type == "go_only" || c.Type == "changed_only" || c.PassesBefore
				line = append(line, fmt.Sprintf("%s:before=%s(expected %s)", c.Type, pyBool(before), pyBool(expectedBefore)))
				if before != expectedBefore {
					failures++
				}
				if c.Type == "go_only" {
					// Go 以外のソースを足すと不合格になることも確かめる。
					if err := os.WriteFile(filepath.Join(workspace, "helper.py"), []byte("print(1)\n"), 0o644); err != nil {
						panic(err)
					}
					with := Checks[c.Type](task, t, c, workspace, "")[0].Pass
					line = append(line, fmt.Sprintf("with-python=%s(expected False)", pyBool(with)))
					if with {
						failures++
					}
					return
				}
				if exists(reference) {
					if err := CopyTree(reference, workspace); err != nil {
						panic(err)
					}
					after := Checks[c.Type](task, t, c, workspace, "")[0]
					line = append(line, "after-reference="+pyBool(after.Pass))
					if !after.Pass {
						failures++
					}
				}
			}()
		}
		fmt.Fprintln(w, strings.Join(line, "  "))
	}
	fmt.Fprintln(w, "selftest failures:", failures)
	return failures
}

func passFail(ok bool) string {
	if ok {
		return "pass"
	}
	return "fail"
}
