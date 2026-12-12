// extract_diff は、Git の差分から指定した実装ファイルの分だけを取り出す。
//
// 使い方（対象リポジトリの中で実行する。標準ライブラリだけを使うので、モジュールの外からも動く）:
//
//	go build -o /path/to/extract_diff /path/to/extract_diff.go
//	/path/to/extract_diff BASE [--target REV] [--path FILE]... [--include FILE]... [--context N]
//
// --snapshot の出力はメイン側で保持し、確認済みの差分だけを復元役に渡す。除外や差分なしの通知は標準エラーに書く。
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const prog = "extract_diff"

var (
	sourceSuffixes      = map[string]bool{".go": true, ".py": true, ".rs": true, ".ts": true, ".rb": true}
	excludedDirectories = map[string]bool{
		"__tests__": true, "test": true, "tests": true, "testdata": true,
		"spec": true, "specs": true, "docs": true, "logs": true,
	}
	excludedFilenames = []string{
		"test_*.py", "*_test.py", "conftest.py", "*_test.rs", "*_test.go",
		"*.test.*", "*.spec.*", "*_spec.rb", "*_test.rb",
	}
	excludedSuffixes = map[string]bool{".log": true, ".md": true, ".rst": true}
	diffOptions      = []string{
		"--patch", "--no-renames", "--no-ext-diff", "--no-textconv", "--no-color", "--submodule=short",
	}
)

const usageLine = "usage: " + prog + " [-h] [--target TARGET] [--path PATH] [--include INCLUDE] [--context CONTEXT] (base | --snapshot)"

const help = usageLine + `

Extract only the approved paths from a Git diff.

positional arguments:
  base               Git baseline revision

options:
  -h, --help         show this help message and exit
  --snapshot         print a Git tree ID for selected working files (no base or target)
  --target TARGET    Git target revision (default: working tree)
  --path PATH        in-scope source file
  --include INCLUDE  additional in-scope file
  --context CONTEXT  unchanged lines around each change (default: 3)
`

// exit は終了コードを持つ終了の合図。
type exit struct{ code int }

var stderr io.Writer = os.Stderr

// usageError は使い方と誤りを標準エラーに書き、終了コード 2 で終える。
func usageError(message string) {
	fmt.Fprintf(stderr, "%s\n%s: error: %s\n", usageLine, prog, message)
	panic(exit{2})
}

// stderrDiscarded は、標準エラーが /dev/null を指しているかを返す。
// 標準エラーが閉じた状態で起動すると、Go のランタイムがそこに /dev/null を開くので、
// 閉じていた場合もこれに当たる（利用者が /dev/null に向けた場合と区別できない）。
func stderrDiscarded() bool {
	if stderr != io.Writer(os.Stderr) {
		return false
	}
	info, err := os.Stderr.Stat()
	if err != nil {
		return true
	}
	null, err := os.Stat(os.DevNull)
	return err == nil && os.SameFile(info, null)
}

// notify は標準エラーでメイン側に知らせる。標準出力は復元役に渡るので、
// 知らせられなければ（標準エラーが閉じているか /dev/null なら）何も出力せずに失敗する。
func notify(message string) {
	if stderrDiscarded() {
		panic(exit{1})
	}
	if _, err := fmt.Fprintf(stderr, "%s: %s\n", prog, message); err != nil {
		panic(exit{1})
	}
}

// repr は文字列を Python の repr と同じ形で引用する。
func repr(s string) string {
	quote := byte('\'')
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		quote = '"'
	}
	var b strings.Builder
	b.WriteByte(quote)
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			fmt.Fprintf(&b, `\udc%02x`, s[i])
		case r == '\\' || r == rune(quote):
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\x%02x`, r)
		case !unicode.IsPrint(r) && r != ' ':
			switch {
			case r <= 0xff:
				fmt.Fprintf(&b, `\x%02x`, r)
			case r <= 0xffff:
				fmt.Fprintf(&b, `\u%04x`, r)
			default:
				fmt.Fprintf(&b, `\U%08x`, r)
			}
		default:
			b.WriteRune(r)
		}
		i += size
	}
	b.WriteByte(quote)
	return b.String()
}

// repoPath はリポジトリのルートからの相対パスを正規化する（Python の PurePosixPath と同じ）。
func repoPath(value string) (string, bool) {
	if !filepath.IsLocal(value) || strings.HasPrefix(value, "/") {
		return "", false
	}
	var parts []string
	for _, part := range strings.Split(value, "/") {
		if part == "" || part == "." {
			continue
		}
		if part == ".." {
			return "", false
		}
		parts = append(parts, part)
	}
	if len(parts) == 0 {
		return "", false
	}
	return strings.Join(parts, "/"), true
}

// suffix は Python の PurePosixPath.suffix と同じく、名前の最後の拡張子を返す（先頭の . は拡張子にしない）。
func suffix(name string) string {
	i := strings.LastIndex(name, ".")
	if 0 < i && i < len(name)-1 {
		return name[i:]
	}
	return ""
}

func excluded(file string) bool {
	parts := strings.Split(file, "/")
	for _, part := range parts[:len(parts)-1] {
		if excludedDirectories[part] {
			return true
		}
	}
	name := parts[len(parts)-1]
	if excludedSuffixes[suffix(name)] {
		return true
	}
	for _, pattern := range excludedFilenames {
		if ok, _ := path.Match(pattern, name); ok {
			return true
		}
	}
	return false
}

type gitError struct{ code int }

func git(dir string, allowed []int, args ...string) []byte {
	return gitWithIndex(dir, "", allowed, args...)
}

func gitWithIndex(dir, index string, allowed []int, args ...string) []byte {
	cmd := exec.Command("git", args...)
	if index != "" {
		cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+index)
	}
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	code := 0
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		code = exitErr.ExitCode()
	} else if err != nil {
		fmt.Fprintln(stderr, err)
		panic(gitError{1})
	}
	for _, ok := range allowed {
		if code == ok {
			return out
		}
	}
	panic(gitError{code})
}

// pathspecs は path そのものに一致し、同じ名前のディレクトリの子孫には一致しない Git のパス指定を返す。
func pathspecs(file string) []string {
	return []string{":(top,literal)" + file, ":(top,literal,exclude)" + file + "/"}
}

// snapshot は対象ファイルだけのツリーを作る。実際のインデックス、参照、作業ツリーは更新しない。
func snapshot(root string, paths []string) []byte {
	dir, err := os.MkdirTemp("", "extract-diff-index-")
	if err != nil {
		fmt.Fprintln(stderr, err)
		panic(exit{1})
	}
	defer os.RemoveAll(dir)
	index := filepath.Join(dir, "index")
	gitWithIndex(root, index, []int{0}, "read-tree", "--empty")
	for _, file := range paths {
		info, err := os.Lstat(filepath.Join(root, file))
		if os.IsNotExist(err) {
			continue // 追加前、または削除後
		}
		if err != nil {
			fmt.Fprintln(stderr, err)
			panic(exit{1})
		}
		if !info.Mode().IsRegular() {
			usageError("snapshot requires a regular file: " + repr(file))
		}
		listed := git(root, []int{0}, "ls-files", "--cached", "--others", "--exclude-standard", "-z", "--", ":(top,literal)"+file)
		if !bytes.Equal(listed, []byte(file+"\x00")) {
			usageError("ignored or ambiguous path: " + repr(file))
		}
		gitWithIndex(root, index, []int{0}, "update-index", "--add", "--", file)
	}
	return gitWithIndex(root, index, []int{0}, "write-tree")
}

type options struct {
	snapshot       bool
	base, target   string
	hasTarget      bool
	paths, include []string
	context        int
}

// parseArgs は引数を読む（Python の argparse と同じく、長い名前の省略（--tar など）と --name=value も受け付ける）。
func parseArgs(args []string) options {
	opts := options{context: 3}
	names := []string{"--context", "--help", "--include", "--path", "--snapshot", "--target"}
	hasBase := false
	var extras []string // 余分な位置引数と不明なオプション（現れた順）
	positional := func(arg string) {
		if hasBase {
			extras = append(extras, arg)
		} else {
			opts.base, hasBase = arg, true
		}
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			for _, rest := range args[i+1:] {
				positional(rest)
			}
			break
		}
		if arg == "-h" {
			fmt.Fprint(os.Stdout, help)
			panic(exit{0})
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" || isNumber(arg) {
			positional(arg)
			continue
		}
		name, value, hasValue := strings.Cut(arg, "=")
		var matches []string
		if strings.HasPrefix(name, "--") {
			for _, candidate := range names {
				if candidate == name {
					matches = []string{candidate}
					break
				}
				if strings.HasPrefix(candidate, name) {
					matches = append(matches, candidate)
				}
			}
		}
		if len(matches) == 0 {
			extras = append(extras, arg)
			continue
		}
		if len(matches) > 1 {
			usageError(fmt.Sprintf("ambiguous option: %s could match %s", name, strings.Join(matches, ", ")))
		}
		name = matches[0]
		if name == "--help" {
			fmt.Fprint(os.Stdout, help)
			panic(exit{0})
		}
		if name == "--snapshot" {
			if hasValue {
				usageError("--snapshot takes no argument")
			}
			opts.snapshot = true
			continue
		}
		if !hasValue {
			if i+1 >= len(args) || (strings.HasPrefix(args[i+1], "-") && !isNumber(args[i+1])) {
				usageError(fmt.Sprintf("argument %s: expected one argument", name))
			}
			i++
			value = args[i]
		}
		switch name {
		case "--target":
			opts.target, opts.hasTarget = value, true
		case "--path", "--include":
			file, ok := repoPath(value)
			if !ok {
				usageError(fmt.Sprintf("argument %s: use a repository-relative file path", name))
			}
			if name == "--path" {
				opts.paths = append(opts.paths, file)
			} else {
				opts.include = append(opts.include, file)
			}
		case "--context":
			n, err := strconv.Atoi(strings.TrimPrefix(strings.TrimSpace(value), "+"))
			if err != nil {
				usageError(fmt.Sprintf("argument --context: invalid int value: %s", repr(value)))
			}
			opts.context = n
		}
	}
	if opts.snapshot && (hasBase || opts.hasTarget) {
		usageError("--snapshot cannot be combined with base or --target")
	}
	if !hasBase && !opts.snapshot {
		usageError("the following arguments are required: base")
	}
	if len(extras) > 0 {
		usageError("unrecognized arguments: " + strings.Join(extras, " "))
	}
	return opts
}

func isNumber(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

func run(args []string, stdout io.Writer) {
	opts := parseArgs(args)
	if opts.context < 0 {
		usageError("--context must be nonnegative")
	}
	options := append(append([]string(nil), diffOptions...), fmt.Sprintf("--unified=%d", opts.context))

	// 指定されたのに出力へ入らないパスは、標準エラーでメイン側に知らせる。
	additional := map[string]bool{}
	for _, file := range opts.include {
		additional[file] = true
	}
	seen := map[string]bool{}
	var paths, unsupported []string
	for _, file := range append(append([]string(nil), opts.paths...), opts.include...) {
		if seen[file] {
			continue
		}
		seen[file] = true
		name := file[strings.LastIndex(file, "/")+1:]
		switch {
		case excluded(file):
			notify(fmt.Sprintf("除外規則（テスト・文書・ログ）に該当するため出力しない: %s", repr(file)))
		case sourceSuffixes[suffix(name)] || additional[file]:
			paths = append(paths, file)
		default:
			unsupported = append(unsupported, file)
		}
	}
	if len(unsupported) > 0 {
		suffixes := make([]string, 0, len(sourceSuffixes))
		for s := range sourceSuffixes {
			suffixes = append(suffixes, s)
		}
		sort.Strings(suffixes)
		quoted := make([]string, len(unsupported))
		for i, file := range unsupported {
			quoted[i] = repr(file)
		}
		usageError(fmt.Sprintf("--path が受け付ける拡張子は %s だけ。対象に含めるなら --include で渡す: %s",
			strings.Join(suffixes, " "), strings.Join(quoted, ", ")))
	}
	if len(paths) == 0 {
		usageError("no allowed paths; supply --path or --include")
	}

	var patches [][]byte
	var treeID []byte
	func() {
		defer func() {
			if r := recover(); r != nil {
				if failure, ok := r.(gitError); ok {
					fmt.Fprintf(stderr, "Git failed with exit code %d\n", failure.code)
					panic(exit{1})
				}
				panic(r)
			}
		}()
		root := string(bytes.TrimSuffix(git("", []int{0}, "rev-parse", "--show-toplevel"), []byte("\n")))
		if opts.snapshot {
			treeID = snapshot(root, paths)
			return
		}
		revisions := []string{opts.base}
		if opts.hasTarget {
			revisions = append(revisions, opts.target)
		}
		for i, revision := range revisions {
			out := git(root, []int{0}, "rev-parse", "--verify", "--end-of-options", revision+"^{tree}")
			revisions[i] = strings.TrimSpace(string(out))
		}
		untracked := map[string]bool{}
		if !opts.hasTarget {
			for _, file := range bytes.Split(git(root, []int{0}, "ls-files", "--others", "--exclude-standard", "-z"), []byte{0}) {
				untracked[string(file)] = true
			}
		}
		for _, file := range paths {
			args := append(append(append([]string{"diff"}, options...), revisions...), "--")
			patch := git(root, []int{0}, append(args, pathspecs(file)...)...)
			if untracked[file] {
				if len(patch) > 0 {
					usageError(fmt.Sprintf("%s has both tracked changes and an untracked copy; use --target", repr(file)))
				}
				args := append(append([]string{"diff"}, options...), "--no-index", "--", os.DevNull, file)
				patch = git(root, []int{0, 1}, args...)
			}
			if len(patch) == 0 {
				notify(fmt.Sprintf("差分を取得できなかったため出力しない: %s", repr(file)))
			}
			patches = append(patches, patch)
		}
	}()

	if opts.snapshot {
		if _, err := stdout.Write(treeID); err != nil {
			panic(exit{1})
		}
		return
	}
	empty := true
	for _, patch := range patches {
		empty = empty && len(patch) == 0
	}
	if empty {
		usageError("no diff for the allowed paths")
	}
	for _, patch := range patches {
		if _, err := stdout.Write(patch); err != nil {
			panic(exit{1})
		}
	}
}

func main() {
	code := 0
	func() {
		defer func() {
			if r := recover(); r != nil {
				e, ok := r.(exit)
				if !ok {
					panic(r)
				}
				code = e.code
			}
		}()
		run(os.Args[1:], os.Stdout)
	}()
	os.Exit(code)
}
