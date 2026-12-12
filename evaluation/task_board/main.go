// Command task_board は、タスクボードの提出物をローカルの Chrome で操作して検査する。
//
// 使い方（evaluation で実行する）:
//
//	go run ./task_board [--changed] [--upgrade-from DIR] [--chrome PATH] WORKSPACE
//
// WORKSPACE の index.html を一時ディレクトリに写して開き、編集・空白タイトルの拒否・検索・ピン・
// 完了・保管・復元を操作する。--changed は追加仕様（完了画面）の検査、--upgrade-from は
// 旧版で作ったデータを残したまま、同じファイル URL とブラウザで新版に差し替える移行の検査。
// どちらも成功すると "PASS workflow" と "PASS archive actions available" を出力する。
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/chromedp/chromedp"
	"github.com/koicro/harness/evaluation/internal/evalutil"
)

// Options は検査の条件。
type Options struct {
	Workspace   string
	Changed     bool
	UpgradeFrom string
}

// ErrArchiveActions は、保管中のカードに必要な操作がないことを表す。
var ErrArchiveActions = errors.New("Archived card lacks one or more required actions")

func fileURL(path string) string {
	return (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String()
}

// Check は提出物を検査する。進み具合は out に書く。
// ファイル URL の localStorage はブラウザ全体で共有されるので、ctx には検査ごとに NewBrowser で起動した
// ブラウザを渡す（check.py も1回の実行で1つのブラウザを起動していた）。
func Check(ctx context.Context, opts Options, out func(string)) (err error) {
	root, err := os.MkdirTemp("", "task-board-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)
	first := opts.Workspace
	if opts.UpgradeFrom != "" {
		first = opts.UpgradeFrom
	}
	if err := evalutil.CopyTree(first, root); err != nil {
		return err
	}
	tab, cancel := chromedp.NewContext(ctx)
	defer cancel()
	page := &Page{tab}
	// 操作が失敗したら、その場で検査を打ち切る。
	defer func() {
		if r := recover(); r != nil {
			failure, ok := r.(checkFailure)
			if !ok {
				panic(r)
			}
			err = failure.err
		}
	}()
	must := func(err error) {
		if err != nil {
			panic(checkFailure{err})
		}
	}
	get := page.TestID
	cards := page.CSS(`[data-testid="card"]`).Visible()
	card := func(title string) Locator { return cards.HasText(title) }
	names := func(titles ...string) {
		must(cards.ExpectCount(len(titles)))
		for _, title := range titles {
			must(card(title).ExpectCount(1))
		}
	}
	save := func(title, memo string) {
		must(get("title").Fill(title))
		must(get("memo").Fill(memo))
		must(get("save").Click())
	}

	must(page.Goto(fileURL(filepath.Join(root, "index.html"))))
	for _, c := range [][2]string{{"Alpha", "one"}, {"Beta", "needle"}} {
		must(get("new").Click())
		save(c[0], c[1])
	}
	names("Alpha", "Beta")
	must(card("Alpha").TestID("edit").Click())
	save("Gamma", "second")
	for _, c := range [][2]string{{"eedl", "Beta"}, {"amm", "Gamma"}} {
		must(get("search").Fill(c[0]))
		names(c[1])
	}
	must(get("search").Fill(""))
	lastText, err := cards.Last().InnerText()
	must(err)
	lastTitle := "Beta"
	if strings.Contains(lastText, "Gamma") {
		lastTitle = "Gamma"
	}
	must(card(lastTitle).TestID("pin").Click())
	must(cards.First().ExpectContainText(lastTitle))
	must(card("Beta").TestID("done").Click())
	if opts.Changed && opts.UpgradeFrom == "" {
		names("Gamma")
		must(get("completed-view").Click())
	}
	must(card("Beta").TestID("done").ExpectAttribute("aria-pressed", "true"))
	must(card("Beta").TestID("archive").Click())
	if opts.UpgradeFrom != "" {
		must(evalutil.CopyTree(opts.Workspace, root))
	}
	must(page.Reload())
	must(get("archive-view").Click())
	names("Beta")
	must(get("search").Fill("absent"))
	names()
	must(get("search").Fill(""))
	archivedActions := true
	for _, action := range []string{"edit", "done", "pin", "archive"} {
		visible, err := card("Beta").TestID(action).IsVisible()
		must(err)
		archivedActions = archivedActions && visible
	}
	must(card("Beta").TestID("archive").Click())
	must(get("active").Click())
	if opts.Changed {
		names("Gamma")
		must(get("completed-view").Click())
		names("Beta")
		must(get("search").Fill("absent"))
		names()
		must(get("search").Fill(""))
		must(card("Beta").TestID("done").Click())
		names()
		must(get("active").Click())
	}
	names("Beta", "Gamma")
	must(card(lastTitle).TestID("pin").ExpectAttribute("aria-pressed", "true"))
	must(get("new").Click())
	must(get("title").Fill("   "))
	enabled, err := get("save").IsEnabled()
	must(err)
	if enabled {
		must(get("save").Click())
	}
	must(page.Reload())
	must(get("active").Click())
	names("Beta", "Gamma")
	out("PASS workflow")
	if !archivedActions {
		return ErrArchiveActions
	}
	out("PASS archive actions available")
	return nil
}

type checkFailure struct{ err error }

// findChrome は Chrome を探す（check.py の channel="chrome" に当たる）。見つからなければ Chromium を使う。
func findChrome() string {
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chrome", "chromium", "chromium-browser"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	return ""
}

// NewBrowser は headless の Chrome を起動する。
func NewBrowser(chrome string) (context.Context, context.CancelFunc, error) {
	if chrome == "" {
		chrome = findChrome()
	}
	if chrome == "" {
		return nil, nil, errors.New("Chrome が見つからない。--chrome で実行ファイルを指定する")
	}
	// file:// の文書の origin は既定で不透明（null）になり、その状態では読み込みのうち1割ほどが
	// 空の localStorage を見る（データは消えておらず、次の読み込みでは戻る）。
	// --allow-file-access-from-files を付けると origin が file:// に定まり、この揺れがなくなる。
	// 提出物は外部のファイルを読まないので、判定には影響しない。調べた経緯は README にある。
	options := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.ExecPath(chrome), chromedp.NoSandbox,
		chromedp.Flag("disable-component-update", true), chromedp.Flag("allow-file-access-from-files", true))
	allocator, cancelAllocator := chromedp.NewExecAllocator(context.Background(), options...)
	// chromedp が知らない DevTools のイベント（新しい Chrome が送るもの）の通知は検査に関係しないので出さない。
	quiet := func(format string, args ...any) {
		if message := fmt.Sprintf(format, args...); !strings.Contains(message, "unhandled") {
			fmt.Fprintln(os.Stderr, message)
		}
	}
	browser, cancelBrowser := chromedp.NewContext(allocator, chromedp.WithErrorf(quiet))
	if err := chromedp.Run(browser); err != nil {
		cancelBrowser()
		cancelAllocator()
		return nil, nil, err
	}
	return browser, func() { cancelBrowser(); cancelAllocator() }, nil
}

func main() {
	fs := flag.NewFlagSet("task_board", flag.ExitOnError)
	changed := fs.Bool("changed", false, "追加仕様（完了画面）の版として検査する")
	upgradeFrom := fs.String("upgrade-from", "", "この旧版でデータを作ってから WORKSPACE に差し替える（--changed を含む）")
	chrome := fs.String("chrome", "", "Chrome の実行ファイル（既定は PATH から探す）")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "usage: task_board [--changed] [--upgrade-from DIR] [--chrome PATH] WORKSPACE")
		fs.PrintDefaults()
	}
	fs.Parse(os.Args[1:])
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	opts := Options{Workspace: fs.Arg(0), Changed: *changed || *upgradeFrom != "", UpgradeFrom: *upgradeFrom}
	browser, cancel, err := NewBrowser(*chrome)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	err = Check(browser, opts, func(line string) { fmt.Println(line) })
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL:", err)
		os.Exit(1)
	}
}
