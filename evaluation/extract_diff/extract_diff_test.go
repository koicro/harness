// Package extractdiff は、プラグインが配布する差分抽出スクリプト
// plugin/skills/spec-reconstruction/scripts/extract_diff.go を外から実行して確かめる。
// 配布手順と同じく、ビルドした実行ファイルを直接呼び出して終了コードを確認する。
package extractdiff

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var binary string

func TestMain(m *testing.M) {
	_, self, _, _ := runtime.Caller(0)
	script := filepath.Join(filepath.Dir(self), "..", "..", "plugin", "skills", "spec-reconstruction", "scripts", "extract_diff.go")
	dir, err := os.MkdirTemp("", "extract-diff-")
	if err != nil {
		panic(err)
	}
	binary = filepath.Join(dir, "extract_diff")
	build := exec.Command("go", "build", "-o", binary, script)
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		panic(err)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// fixture は基準版をコミットし、作業ツリーに変更を加えたリポジトリを作る。
func fixture(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid"}, args...)...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(repo, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q")
	write("pkg/a.go", "package pkg\n\nfunc F() int { return 1 }\n")
	write("pkg/a_test.go", "package pkg\n")
	write("pkg/testdata/in.go", "x\n")
	write("docs/guide.md", "# doc\n")
	write("go.mod", "module example.invalid/m\n")
	git("add", "-A")
	git("commit", "-qm", "base")
	write("pkg/a.go", "package pkg\n\nfunc F() int { return 2 }\n")
	write("pkg/a_test.go", "package pkg\n// t\n")
	write("pkg/testdata/in.go", "y\n")
	write("docs/guide.md", "# doc2\n")
	write("pkg/new.go", "package pkg\n\nfunc G() {}\n")
	return repo
}

type result struct {
	stdout, stderr string
	code           int
}

func run(t *testing.T, repo string, args ...string) result {
	t.Helper()
	cmd := exec.Command(binary, args...)
	cmd.Dir = repo
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	code := 0
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return result{stdout.String(), stderr.String(), code}
}

func TestGoSourcesAndExclusions(t *testing.T) {
	repo := fixture(t)
	got := run(t, repo, "HEAD", "--path", "pkg/a.go", "--path", "pkg/new.go",
		"--path", "pkg/a_test.go", "--path", "pkg/testdata/in.go", "--include", "go.mod")
	if got.code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", got.code, got.stderr)
	}
	for _, want := range []string{"+func F() int { return 2 }", "+++ b/pkg/new.go", "+func G() {}"} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, got.stdout)
		}
	}
	for _, unwanted := range []string{"a_test.go", "testdata", "go.mod"} {
		if strings.Contains(got.stdout, unwanted) {
			t.Errorf("stdout contains %q:\n%s", unwanted, got.stdout)
		}
	}
	for _, want := range []string{
		"extract_diff: 除外規則（テスト・文書・ログ）に該当するため出力しない: 'pkg/a_test.go'",
		"extract_diff: 除外規則（テスト・文書・ログ）に該当するため出力しない: 'pkg/testdata/in.go'",
		"extract_diff: 差分を取得できなかったため出力しない: 'go.mod'",
	} {
		if !strings.Contains(got.stderr, want) {
			t.Errorf("stderr lacks %q:\n%s", want, got.stderr)
		}
	}
}

func TestExitCodes(t *testing.T) {
	repo := fixture(t)
	cases := []struct {
		name string
		args []string
		code int
		msg  string
	}{
		{"all excluded", []string{"HEAD", "--path", "docs/guide.md"}, 2, "no allowed paths"},
		{"unsupported suffix", []string{"HEAD", "--path", "go.mod"}, 2, "--include"},
		{"parent directory", []string{"HEAD", "--path", "../x.go"}, 2, "extract_diff: error:"},
		{"missing base", []string{"no-such-rev", "--path", "pkg/a.go"}, 1, "Git failed with exit code"},
		{"no base", nil, 2, "the following arguments are required: base"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := run(t, repo, c.args...)
			if got.code != c.code {
				t.Errorf("exit %d, want %d; stderr:\n%s", got.code, c.code, got.stderr)
			}
			if !strings.Contains(got.stderr, c.msg) {
				t.Errorf("stderr lacks %q:\n%s", c.msg, got.stderr)
			}
			if c.code != 0 && got.stdout != "" {
				t.Errorf("stdout should be empty on failure:\n%s", got.stdout)
			}
		})
	}
}

// 通知が必要なのに標準エラーが捨てられていれば、黙って成功せずに失敗する。
func TestDiscardedStderr(t *testing.T) {
	repo := fixture(t)
	devnull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer devnull.Close()
	for _, c := range []struct {
		args []string
		code int
	}{
		{[]string{"HEAD", "--path", "pkg/a.go", "--path", "pkg/a_test.go"}, 1},
		{[]string{"HEAD", "--path", "pkg/a.go"}, 0},
	} {
		cmd := exec.Command(binary, c.args...)
		cmd.Dir = repo
		var stdout bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, devnull
		err := cmd.Run()
		code := 0
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			code = exit.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if code != c.code {
			t.Errorf("%v: exit %d, want %d", c.args, code, c.code)
		}
		if c.code != 0 && stdout.Len() != 0 {
			t.Errorf("%v: stdout should be empty on failure", c.args)
		}
	}
}

// 同一ファイルの利用者の編集を残したまま、着手時からの差だけを復元対象にする。
func TestSnapshotSeparatesExistingChanges(t *testing.T) {
	repo := fixture(t)
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %v: %s", args, err, out)
		}
		return string(out)
	}
	git("add", "pkg/a.go")
	index := git("ls-files", "--stage")
	write := func(file, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(repo, file), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	before := "package pkg\nconst limit = 2\nconst period = 10\n"
	write("pkg/a.go", before)
	paths := []string{"--path", "pkg/a.go", "--path", "pkg/new.go", "--path", "pkg/a_test.go", "--path", "pkg/added.go"}
	snapshot := func() string {
		t.Helper()
		r := run(t, repo, append([]string{"--snapshot"}, paths...)...)
		if r.code != 0 || !strings.Contains(r.stderr, "pkg/a_test.go") {
			t.Fatalf("%+v", r)
		}
		return strings.TrimSpace(r.stdout)
	}
	base := snapshot()
	write("pkg/a.go", strings.Replace(before, "10", "20", 1))
	write("pkg/new.go", "package pkg\n\nfunc H() {}\n")
	write("pkg/added.go", "package pkg\n")
	target := snapshot()
	got := run(t, repo, append([]string{base, "--target", target, "--context", "0"}, paths...)...)
	if got.code != 0 || !strings.Contains(got.stdout, "+const period = 20") || !strings.Contains(got.stdout, "-func G()") || !strings.Contains(got.stdout, "+++ b/pkg/added.go") || strings.Contains(got.stdout, "+const limit") || strings.Contains(got.stdout, "pkg/a_test.go") {
		t.Fatalf("%+v", got)
	}
	if index != git("ls-files", "--stage") {
		t.Fatal("snapshot changed the real index")
	}
	// 再抽出はその後の編集に左右されない。
	write("pkg/a.go", "package pkg\n")
	again := run(t, repo, append([]string{base, "--target", target, "--context", "0"}, paths...)...)
	if again != got {
		t.Errorf("fixed diff changed: %+v", again)
	}
	if same := run(t, repo, base, "--target", base, "--path", "pkg/a.go"); same.code != 2 || same.stdout != "" {
		t.Errorf("unchanged: %+v", same)
	}
}

func TestSnapshotRejectsUnsafeInputs(t *testing.T) {
	repo := fixture(t)
	for name, content := range map[string]string{".gitignore": "local.go\n", "local.go": "package local\n"} {
		if err := os.WriteFile(filepath.Join(repo, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{
		{"--path", "local.go"}, {"--include", "pkg"}, {"--path", "pkg/a_test.go"},
		{"HEAD", "--path", "pkg/a.go"}, {"--target", "HEAD", "--path", "pkg/a.go"},
	} {
		got := run(t, repo, append([]string{"--snapshot"}, args...)...)
		if got.code != 2 || got.stdout != "" {
			t.Errorf("%v: %+v", args, got)
		}
	}
}
