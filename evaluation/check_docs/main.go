// Command check_docs は、Markdown のローカルリンクと見出しのアンカー、Skill と評価の対応を検査する。
//
// 使い方（evaluation で実行する）:
//
//	go run ./check_docs [--root DIR]
//
// 検査するのは、Git が管理する（または無視されていない未追跡の）*.md のうち、コードブロックの外にある
// インラインのリンク。リンク先のファイルがないか、.md の見出しにないアンカーを指していれば誤りとする。
// あわせて、plugin/skills の各 Skill が起動条件の振り分け（routing_cases.tsv）、比較評価の課題、
// 版の作成（internal/skills）のすべてに現れ、詳細設計のファイルがあることを確かめる。
// routing_cases.tsv で期待が (none) の行は、どの Skill も起動しない依頼で、この対応には数えない。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/koicro/harness/evaluation/internal/evalutil"
	"github.com/koicro/harness/evaluation/internal/skills"
)

var (
	fenceMarker = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
	heading     = regexp.MustCompile(`^#{1,6}\s+(.+)`)
	inlineLink  = regexp.MustCompile(`\]\(([^)]+)\)`)
	urlScheme   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
)

// Line は Markdown の1行（コードブロックの外）。
type Line struct {
	Number int
	Text   string
}

// MarkdownLines はコードブロックの外の行を返す。フェンスの行そのものは含めない。
func MarkdownLines(text, name string) ([]Line, error) {
	var lines []Line
	fence := ""
	for i, line := range evalutil.SplitLines(text) {
		stripped := strings.TrimSpace(line)
		if fence != "" {
			if strings.HasPrefix(stripped, fence) && strings.Trim(stripped, fence[:1]) == "" {
				fence = ""
			}
		} else if m := fenceMarker.FindStringSubmatch(line); m != nil {
			fence = m[1]
		} else {
			lines = append(lines, Line{i + 1, line})
		}
	}
	if fence != "" {
		return nil, fmt.Errorf("%s: unclosed code fence", name)
	}
	return lines, nil
}

// slug は見出しの文字列からアンカーを作る（文字・数字・_・空白・- 以外を除き、小文字にして空白を - にする）。
func slug(text string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(text)) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' || r == ' ' || r == '-' {
			b.WriteRune(r)
		}
	}
	return strings.ReplaceAll(b.String(), " ", "-")
}

// Anchors は Markdown の見出しのアンカーを返す。同じ見出しには -1、-2 と番号を付ける。
func Anchors(lines []Line) map[string]bool {
	seen := map[string]bool{}
	for _, line := range lines {
		m := heading.FindStringSubmatch(line.Text)
		if m == nil {
			continue
		}
		base := slug(m[1])
		anchor := base
		for i := 1; seen[anchor]; i++ {
			anchor = fmt.Sprintf("%s-%d", base, i)
		}
		seen[anchor] = true
	}
	return seen
}

// splitURL は Python の urllib.parse.urlsplit と同じく、リンクを外部（scheme か netloc がある）か、
// パスとアンカーに分ける。
func splitURL(href string) (external bool, path, fragment string) {
	if i := strings.Index(href, "#"); i >= 0 {
		href, fragment = href[:i], href[i+1:]
	}
	if i := strings.Index(href, "?"); i >= 0 {
		href = href[:i]
	}
	if urlScheme.MatchString(href) || strings.HasPrefix(href, "//") {
		return true, "", ""
	}
	return false, href, fragment
}

// unquote は %XX を UTF-8 として戻す。不正な並びはそのまま残す（Python の urllib.parse.unquote と同じ）。
func unquote(s string) string {
	if !strings.Contains(s, "%") {
		return s
	}
	var raw []byte
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]) {
			raw = append(raw, unhex(s[i+1])<<4|unhex(s[i+2]))
			i += 2
			continue
		}
		raw = append(raw, s[i])
	}
	return strings.ToValidUTF8(string(raw), "�")
}

func isHex(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

func unhex(c byte) byte {
	switch {
	case c <= '9':
		return c - '0'
	case c <= 'F':
		return c - 'A' + 10
	default:
		return c - 'a' + 10
	}
}

// pySet は文字列の集合を Python の set の表記にする（順序は名前順）。
func pySet(items map[string]bool) string {
	if len(items) == 0 {
		return "set()"
	}
	names := make([]string, 0, len(items))
	for name := range items {
		names = append(names, "'"+name+"'")
	}
	sort.Strings(names)
	return "{" + strings.Join(names, ", ") + "}"
}

func difference(a, b map[string]bool) map[string]bool {
	out := map[string]bool{}
	for k := range a {
		if !b[k] {
			out[k] = true
		}
	}
	return out
}

func equal(a, b map[string]bool) bool {
	return len(difference(a, b)) == 0 && len(difference(b, a)) == 0
}

// Check はリポジトリ root を検査し、誤りの一覧と、成功時の要約を返す。
func Check(root string) ([]string, string, error) {
	listing, err := evalutil.Sh([]string{"git", "ls-files", "-co", "--exclude-standard", "-z", "--", "*.md"}, root, time.Minute)
	if err != nil {
		return nil, "", err
	}
	if listing.Code != 0 {
		return nil, "", fmt.Errorf("git ls-files: %s", listing.Stderr)
	}
	var files []string
	for _, name := range strings.Split(listing.Stdout, "\x00") {
		if name == "" {
			continue
		}
		if info, err := os.Stat(filepath.Join(root, name)); err == nil && info.Mode().IsRegular() {
			files = append(files, name)
		}
	}
	parsed := map[string][]Line{}
	parse := func(path string) ([]Line, error) {
		if lines, ok := parsed[path]; ok {
			return lines, nil
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		rel, _ := filepath.Rel(root, path)
		lines, err := MarkdownLines(string(text), rel)
		if err != nil {
			return nil, err
		}
		parsed[path] = lines
		return lines, nil
	}

	var errors []string
	links := 0
	graph := map[string][]string{}
	for _, name := range files {
		path := filepath.Join(root, name)
		lines, err := parse(path)
		if err != nil {
			return nil, "", err
		}
		for _, line := range lines {
			for _, m := range inlineLink.FindAllStringSubmatch(line.Text, -1) {
				href := m[1]
				external, urlPath, fragment := splitURL(href)
				if external {
					continue
				}
				links++
				target := path
				if urlPath != "" {
					target = filepath.Join(filepath.Dir(path), unquote(urlPath))
				}
				ok := evalutil.Exists(target)
				if ok && filepath.Ext(target) == ".md" {
					graph[path] = append(graph[path], target)
				}
				if ok && fragment != "" && filepath.Ext(target) == ".md" {
					targetLines, err := parse(target)
					if err != nil {
						return nil, "", err
					}
					ok = Anchors(targetLines)[unquote(fragment)]
				}
				if !ok {
					errors = append(errors, fmt.Sprintf("%s:%d: %s", filepath.ToSlash(name), line.Number, href))
				}
			}
		}
	}

	errors = append(errors, checkPlugin(root, parsed, graph)...)
	skillDirs, err := filepath.Glob(filepath.Join(root, "plugin", "skills", "*", "SKILL.md"))
	if err != nil {
		return nil, "", err
	}
	pluginSkills := map[string]bool{}
	for _, p := range skillDirs {
		name := filepath.Base(filepath.Dir(p))
		pluginSkills[name] = true
		if skillName(parsed[p]) != name {
			errors = append(errors, fmt.Sprintf("%s: expected front matter name %q", p, name))
		}
	}
	routing, err := os.ReadFile(filepath.Join(root, "evaluation", "skill_routing", "routing_cases.tsv"))
	if err != nil {
		return nil, "", err
	}
	routed := map[string]bool{}
	prompts := map[string]int{}
	for i, line := range evalutil.SplitLines(string(routing)) {
		fields := strings.Split(line, "\t")
		if len(fields) != 2 || strings.TrimSpace(fields[0]) == "" || fields[1] == "" {
			return nil, "", fmt.Errorf("routing_cases.tsv: expected prompt and skill: %q", line)
		}
		prompt := strings.TrimSpace(fields[0])
		if first := prompts[prompt]; first != 0 {
			errors = append(errors, fmt.Sprintf("routing_cases.tsv:%d: duplicate prompt from line %d", i+1, first))
		}
		prompts[prompt] = i + 1
		// (none) は、このプラグインの Skill が起動しないことを期待する依頼を表す。
		if fields[1] != "(none)" {
			routed[fields[1]] = true
		}
	}
	taskFiles, err := filepath.Glob(filepath.Join(root, "evaluation", "ablation", "tasks", "*", "task.json"))
	if err != nil {
		return nil, "", err
	}
	tasks := map[string]bool{}
	for _, p := range taskFiles {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, "", err
		}
		var task struct {
			Skill *string `json:"skill"`
		}
		if err := json.Unmarshal(data, &task); err != nil {
			return nil, "", fmt.Errorf("%s: %w", p, err)
		}
		if task.Skill == nil {
			return nil, "", fmt.Errorf("%s: no skill", p)
		}
		tasks[*task.Skill] = true
	}
	variants := map[string]bool{}
	for _, r := range skills.References {
		variants[r.Skill] = true
	}
	for _, coverage := range []struct {
		label string
		names map[string]bool
	}{{"routing", routed}, {"tasks", tasks}, {"variants", variants}} {
		if !equal(coverage.names, pluginSkills) {
			errors = append(errors, fmt.Sprintf("%s: missing=%s, unknown=%s", coverage.label,
				pySet(difference(pluginSkills, coverage.names)), pySet(difference(coverage.names, pluginSkills))))
		}
	}
	for _, r := range skills.References {
		info, err := os.Stat(filepath.Join(root, "plugin", "references", r.Reference))
		if err != nil || !info.Mode().IsRegular() {
			errors = append(errors, fmt.Sprintf("%s: missing %s", r.Skill, r.Reference))
		}
	}
	summary := fmt.Sprintf("%d Markdown files, %d local links, %d Skills OK", len(files), links, len(pluginSkills))
	return errors, summary, nil
}

func defaultRoot() string {
	if _, file, _, ok := runtime.Caller(0); ok {
		root := filepath.Dir(filepath.Dir(filepath.Dir(file)))
		if evalutil.Exists(filepath.Join(root, "plugin", "skills")) {
			return root
		}
	}
	if r, err := evalutil.Sh([]string{"git", "rev-parse", "--show-toplevel"}, ".", time.Minute); err == nil && r.Code == 0 {
		return strings.TrimSpace(r.Stdout)
	}
	return "."
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check_docs", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", defaultRoot(), "検査するリポジトリのルート")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	errors, summary, err := Check(*root)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if len(errors) > 0 {
		fmt.Fprintln(stderr, strings.Join(errors, "\n"))
		return 1
	}
	fmt.Fprintln(stdout, summary)
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
