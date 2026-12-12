package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/koicro/harness/evaluation/internal/evalutil"
)

var (
	testResult = regexp.MustCompile(`test result: \w+\. (\d+) passed; (\d+) failed`)
	testName   = regexp.MustCompile(`#\[test\]\s*fn (\w+)`)
	failedTest = regexp.MustCompile(`(?m)^    (\w+)$`)
	clippyWarn = regexp.MustCompile(`(?m)^[^\s].*: warning: `)
	// goTest は Go の隠しテストの関数名。採点の記録では、接頭辞 Test_ を除いた名前（judgment_... など）を使う。
	goTest = regexp.MustCompile(`(?m)^func (Test_\w+)\(t \*testing\.T\)`)
)

const (
	commandTimeout = 900 * time.Second
	// goTestTimeout は Go の隠しテストの1つにかける上限。止まらないテストは不合格にする。
	goTestTimeout = 120 * time.Second
)

// goEnv は、モジュールやツールチェーンを取りに行かず、手元の Go だけで動かす環境変数。
func goEnv() []string { return []string{"GOTOOLCHAIN=local", "GOPROXY=off"} }

// cargoEnv は cargo に渡す環境変数。target_dir は1つのクレートの写しにだけ使う。
// 版の違うクレートで共有すると、写したソースの更新時刻が古いため cargo が別の版の成果物を
// 最新とみなし、違う版のコードを採点してしまう。
func cargoEnv(targetDir string) []string {
	return []string{"CARGO_TARGET_DIR=" + targetDir, "CARGO_TERM_COLOR=never"}
}

// copySource はソースを写す。.git と target は写さない。
func copySource(source, target string) error {
	return evalutil.CopyTree(source, target, ".git", "target")
}

// sh はコマンドを実行する。終了コードが 0 以外でも誤りにしないが、時間切れは誤りにする。
func sh(args []string, dir string, env []string) (evalutil.Result, error) {
	r, err := evalutil.Sh(args, dir, commandTimeout, env...)
	if err == nil && r.TimedOut {
		err = fmt.Errorf("%s が %s で終わらなかった", strings.Join(args, " "), commandTimeout)
	}
	return r, err
}

// Graded は隠しテストの採点の結果。Hidden はテストの名前と合否を、隠しテストに書いた順に持つ。
type Graded struct {
	Compiled bool
	Hidden   *evalutil.OrderedMap
	Detail   string
}

// Record は記録の欄（compiled、hidden、hidden_detail）にする。
func (g *Graded) Record() *evalutil.OrderedMap {
	m := evalutil.NewOrderedMap()
	m.Set("compiled", g.Compiled)
	m.Set("hidden", g.Hidden)
	m.Set("hidden_detail", g.Detail)
	return m
}

// Count は接頭辞が prefix の隠しテストの合格数と数を返す。
func (g *Graded) Count(prefix string) (passed, total int) {
	for _, name := range g.Hidden.Keys() {
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		total++
		if v, _ := g.Hidden.Get(name); v == true {
			passed++
		}
	}
	return passed, total
}

// Grade は source に隠しテストを加えて走らせ、テストごとの合否を返す。tags は Go のビルドタグ（参照実装の読み方）。
func Grade(t *Task, source, work string, tags []string) (*Graded, error) {
	text, err := os.ReadFile(t.Hidden)
	if err != nil {
		return nil, err
	}
	if t.Language == "go" {
		return gradeGo(string(text), source, work, tags)
	}
	return gradeRust(string(text), source, work)
}

func gradeRust(text, source, work string) (*Graded, error) {
	crate := filepath.Join(work, "grade")
	if err := copySource(source, crate); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(crate, "tests"), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(crate, "tests", "zz_hidden.rs"), []byte(text), 0o644); err != nil {
		return nil, err
	}
	var names []string
	for _, m := range testName.FindAllStringSubmatch(text, -1) {
		names = append(names, m[1])
	}
	r, err := sh([]string{"cargo", "test", "-q", "--no-fail-fast", "--test", "zz_hidden"}, crate,
		cargoEnv(filepath.Join(crate, "target")))
	if err != nil {
		return nil, err
	}
	output := r.Stdout + r.Stderr
	// コンパイルできなければ、すべてのテストを失敗とみなす。
	compiled := testResult.MatchString(output)
	failed := map[string]bool{}
	if compiled {
		for _, m := range failedTest.FindAllStringSubmatch(output, -1) {
			failed[m[1]] = true
		}
	}
	hidden := evalutil.NewOrderedMap()
	for _, name := range names {
		hidden.Set(name, compiled && !failed[name])
	}
	detail := ""
	if r.Code != 0 {
		detail = evalutil.TailRunes(output, 2500)
	}
	return &Graded{Compiled: compiled, Hidden: hidden, Detail: detail}, nil
}

// gradeGo は隠しテストを別のパッケージ（zz_hidden）の外部テストとして加え、1つずつ実行する。
// エージェントの書いたテストはこのパッケージに入らないので、その成否は採点に影響しない。
// 1つのテストの panic でテストの実行ファイル全体が止まるので、テストごとに実行する。
func gradeGo(text, source, work string, tags []string) (*Graded, error) {
	module := filepath.Join(work, "grade")
	if err := copySource(source, module); err != nil {
		return nil, err
	}
	hiddenDir := filepath.Join(module, "zz_hidden")
	// エージェントが同じ名前のディレクトリを作っていても、隠しテストだけのパッケージにする。
	if err := os.RemoveAll(hiddenDir); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(hiddenDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(hiddenDir, "hidden_test.go"), []byte(text), 0o644); err != nil {
		return nil, err
	}
	var names []string
	for _, m := range goTest.FindAllStringSubmatch(text, -1) {
		names = append(names, m[1])
	}
	binary, err := filepath.Abs(filepath.Join(work, "hidden.test"))
	if err != nil {
		return nil, err
	}
	args := []string{"go", "test", "-c", "-o", binary}
	if len(tags) > 0 {
		args = append(args, "-tags", strings.Join(tags, ","))
	}
	build, err := sh(append(args, "./zz_hidden/"), module, goEnv())
	if err != nil {
		return nil, err
	}
	hidden := evalutil.NewOrderedMap()
	if build.Code != 0 {
		for _, name := range names {
			hidden.Set(strings.TrimPrefix(name, "Test_"), false)
		}
		return &Graded{Compiled: false, Hidden: hidden, Detail: evalutil.TailRunes(build.Stdout+build.Stderr, 2500)}, nil
	}
	var details []string
	for _, name := range names {
		r, err := evalutil.Sh([]string{binary, "-test.run", "^" + name + "$", "-test.v", "-test.count", "1",
			"-test.timeout", "60s"}, hiddenDir, goTestTimeout, goEnv()...)
		if err != nil {
			return nil, err
		}
		passed, output := r.Code == 0 && strings.Contains(r.Stdout, "--- PASS: "+name+" "), r.Stdout+r.Stderr
		if r.TimedOut {
			passed, output = false, fmt.Sprintf("%s: %d 秒で終わらなかった", name, int(goTestTimeout.Seconds()))
		}
		hidden.Set(strings.TrimPrefix(name, "Test_"), passed)
		if !passed {
			details = append(details, evalutil.TailRunes(output, 800))
		}
	}
	return &Graded{Compiled: true, Hidden: hidden, Detail: evalutil.TailRunes(strings.Join(details, "\n"), 2500)}, nil
}

// Quality はエージェントの最終版の自前テストと、lint・書式の結果。
func Quality(t *Task, snapshot, work string) (*evalutil.OrderedMap, error) {
	if t.Language == "go" {
		return qualityGo(snapshot, work)
	}
	return qualityRust(snapshot, work)
}

// lineCount は root の下の、名前が suffix で終わるファイルの行数（Python の str.splitlines の数え方）の合計。
func lineCount(root, suffix string) (int, error) {
	lines := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), suffix) {
			return err
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		lines += len(evalutil.SplitLines(string(text)))
		return nil
	})
	return lines, err
}

// qualityRust は evaluation/evolution の Quality と同じ欄を測る。
func qualityRust(snapshot, work string) (*evalutil.OrderedMap, error) {
	crate := filepath.Join(work, "quality")
	if err := copySource(snapshot, crate); err != nil {
		return nil, err
	}
	env := cargoEnv(filepath.Join(crate, "target"))
	own, err := sh([]string{"cargo", "test", "-q", "--no-fail-fast"}, crate, env)
	if err != nil {
		return nil, err
	}
	tests := 0
	for _, m := range testResult.FindAllStringSubmatch(own.Stdout+own.Stderr, -1) {
		var passed, failed int
		fmt.Sscan(m[1], &passed)
		fmt.Sscan(m[2], &failed)
		tests += passed + failed
	}
	clippy, err := sh([]string{"cargo", "clippy", "--all-targets", "--message-format", "short"}, crate, env)
	if err != nil {
		return nil, err
	}
	format, err := sh([]string{"cargo", "fmt", "--check"}, crate, nil)
	if err != nil {
		return nil, err
	}
	lines, err := lineCount(crate, ".rs")
	if err != nil {
		return nil, err
	}
	m := evalutil.NewOrderedMap()
	m.Set("own_tests_pass", own.Code == 0)
	m.Set("own_tests", tests)
	m.Set("clippy_ok", clippy.Code == 0)
	m.Set("clippy_warnings", len(clippyWarn.FindAllString(clippy.Stderr, -1)))
	m.Set("fmt_ok", format.Code == 0)
	m.Set("rust_lines", lines)
	return m, nil
}

func qualityGo(snapshot, work string) (*evalutil.OrderedMap, error) {
	module := filepath.Join(work, "quality")
	if err := copySource(snapshot, module); err != nil {
		return nil, err
	}
	own, err := sh([]string{"go", "test", "-json", "-count=1", "-timeout", "120s", "./..."}, module, goEnv())
	if err != nil {
		return nil, err
	}
	// 最上位のテスト（サブテストを除く）を、パッケージと名前の組で数える。
	type key struct{ pkg, test string }
	tests := map[key]string{}
	for _, line := range jsonLines(own.Stdout) {
		var event struct{ Action, Package, Test string }
		if json.Unmarshal([]byte(line), &event) != nil || event.Test == "" || strings.Contains(event.Test, "/") {
			continue
		}
		if event.Action == "pass" || event.Action == "fail" || event.Action == "skip" {
			tests[key{event.Package, event.Test}] = event.Action
		}
	}
	failed := 0
	for _, action := range tests {
		if action == "fail" {
			failed++
		}
	}
	vet, err := sh([]string{"go", "vet", "./..."}, module, goEnv())
	if err != nil {
		return nil, err
	}
	format, err := sh([]string{"gofmt", "-l", "."}, module, goEnv())
	if err != nil {
		return nil, err
	}
	lines, err := lineCount(module, ".go")
	if err != nil {
		return nil, err
	}
	version, err := sh([]string{"go", "version"}, module, goEnv())
	if err != nil {
		return nil, err
	}
	m := evalutil.NewOrderedMap()
	m.Set("own_tests_pass", own.Code == 0)
	m.Set("own_tests", len(tests))
	m.Set("own_tests_failed", failed)
	m.Set("vet_ok", vet.Code == 0)
	m.Set("fmt_ok", format.Code == 0 && strings.TrimSpace(format.Stdout) == "")
	m.Set("go_lines", lines)
	m.Set("go_version", strings.TrimSpace(version.Stdout))
	return m, nil
}

// ReferenceVersion は参照実装を、既定の feature を切り替えた読み方として target に作る。
// Go ではビルドタグを採点のときに渡すので、写すだけにする。
func (t *Task) ReferenceVersion(features []string, target string) (string, error) {
	if err := copySource(t.ReferenceDir, target); err != nil {
		return "", err
	}
	if t.Language == "go" {
		return target, nil
	}
	manifest := filepath.Join(target, "Cargo.toml")
	text, err := os.ReadFile(manifest)
	if err != nil {
		return "", err
	}
	list, err := evalutil.Encode(append([]string{}, features...))
	if err != nil {
		return "", err
	}
	replaced := strings.ReplaceAll(string(text), "[features]\n", "[features]\ndefault = "+string(list)+"\n")
	return target, os.WriteFile(manifest, []byte(replaced), 0o644)
}

func selftestCommand(argv []string) (int, error) {
	fs := flag.NewFlagSet("selftest", flag.ExitOnError)
	task := fs.String("task", "", "課題（必須）")
	work := fs.String("work", "", "作業用ディレクトリ（リポジトリの外に置く。必須）")
	fs.Parse(argv)
	if *task == "" || *work == "" {
		return 0, fmt.Errorf("--task と --work は必須")
	}
	return Selftest(*task, *work)
}

// Selftest は種と参照実装の各読み方を採点し、期待と違う合否の数を返す。
func Selftest(name, work string) (int, error) {
	t, err := LoadTask(name)
	if err != nil {
		return 0, err
	}
	if err := os.RemoveAll(work); err != nil {
		return 0, err
	}
	if err := os.MkdirAll(work, 0o755); err != nil {
		return 0, err
	}
	failures := 0
	seed, err := Grade(t, t.Seed, filepath.Join(work, "seed"), nil)
	if err != nil {
		return 0, err
	}
	line := "seed compiled=" + evalutil.PyBool(seed.Compiled)
	if seed.Compiled {
		line += "  !UNEXPECTED"
		failures++
	}
	fmt.Println(line)
	for _, reference := range t.References {
		version, err := t.ReferenceVersion(reference.Features, filepath.Join(work, "ref-"+reference.Name))
		if err != nil {
			return 0, err
		}
		var tags []string
		if t.Language == "go" {
			tags = reference.Features
		}
		graded, err := Grade(t, version, filepath.Join(work, "grade-"+reference.Name), tags)
		if err != nil {
			return 0, err
		}
		parts := []string{reference.Name + ":"}
		for _, test := range graded.Hidden.Keys() {
			v, _ := graded.Hidden.Get(test)
			passed := v == true
			expected := true
			for _, prefix := range reference.ExpectedFail {
				if strings.HasPrefix(test, prefix) {
					expected = false
				}
			}
			result := "fail"
			if passed {
				result = "pass"
			}
			if passed != expected {
				result += "!UNEXPECTED"
				failures++
			}
			parts = append(parts, test+"="+result)
		}
		fmt.Println(strings.Join(parts, "\n  "))
		if !graded.Compiled {
			fmt.Println(graded.Detail)
		}
	}
	fmt.Println("selftest failures:", failures)
	return failures, nil
}
