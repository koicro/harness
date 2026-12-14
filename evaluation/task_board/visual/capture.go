package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/koicro/harness/evaluation/internal/evalutil"
)

// Viewport は撮影する画面の幅。
type Viewport struct {
	Name          string
	Width, Height int64
	Scale         float64
	Mobile        bool
}

// Viewports は撮影する画面の幅。狭い画面は文字が読めるよう2倍で撮る。
var Viewports = []Viewport{
	{"desktop", 1280, 800, 1, false},
	{"mobile", 390, 844, 2, true},
}

// Step は撮影の筋書きの1手。Shot が空でなければ、この手の後に撮る。
// 画像は利用者が開いたときに見える範囲（画面の高さ）で撮る。Full は画面を縦に伸ばしてページ全体を撮る。
// ページ全体を画面の外まで撮る方法（captureBeyondViewport）は、固定配置の要素を画面の高さまでしか描かず、
// 実際にはない切れ目が写るので使わない。
type Step struct {
	Shot   string // 画像の名前（状態）
	Action string // ページで評価する式（__vt を使う）
	Full   bool
}

// State は撮影する状態と、その前に行った操作の説明（評価者に渡す states.md）。
type State struct{ Name, Description string }

// States は撮影する状態。Scenario の Shot と同じ順。
var States = []State{
	{"01-empty", "初めて開いた直後（タスクなし）"},
	{"02-form", "「新規」を押して入力フォームを開いた"},
	{"03-list", "5件のタスクを追加し、1件をピン、1件を完了、1件を保管した後の通常の一覧"},
	{"03-list-full", "03-list と同じ状態のページ全体（画面を縦に伸ばして撮った）"},
	{"04-edit", "長いタイトルのタスクの「編集」を押した"},
	{"05-search-empty", "どのタスクにも当たらない語で検索した"},
	{"06-archive", "保管の一覧に切り替えた"},
}

type seedTask struct{ Title, Memo string }

// seedTasks は一覧の状態を作るタスク。長いタイトル、複数行のメモ、空のメモを含める。
var seedTasks = []seedTask{
	{"牛乳を買う", "低脂肪のもの"},
	{"週次レポートを書いて金曜の午後までにチームへ共有する（先月分の数値と比較のグラフも添える）",
		"1. 売上の集計\n2. 問い合わせ件数の推移\n3. 来週の予定"},
	{"歯医者の予約", ""},
	{"引っ越しの準備", "段ボール、ガムテープ、不用品の回収の依頼"},
	{"読書メモ", "第3章まで読んだ。設計の判断を記録に残す話が参考になった。次は第4章の測定の話を読み、" +
		"自分のチームで試せることを3つ書き出す。図書館の返却期限は来週の水曜日。"},
}

const longTitle = "週次レポートを書いて"

// Scenario は撮影の筋書き。各手は前の手の結果に積み上がる。
func Scenario() []Step {
	steps := []Step{
		{"01-empty", "", false},
		{"02-form", `__vt.click("new")`, false},
		{"", fmt.Sprintf(`__vt.fill("title", %q); __vt.fill("memo", %q); __vt.click("save")`,
			seedTasks[0].Title, seedTasks[0].Memo), false},
	}
	for _, task := range seedTasks[1:] {
		steps = append(steps,
			Step{"", `__vt.click("new")`, false},
			Step{"", fmt.Sprintf(`__vt.fill("title", %q); __vt.fill("memo", %q); __vt.click("save")`, task.Title, task.Memo), false})
	}
	return append(steps,
		Step{"", `__vt.click("pin", "歯医者の予約")`, false},
		Step{"", `__vt.click("done", "牛乳を買う")`, false},
		Step{"", `__vt.click("archive", "引っ越しの準備")`, false},
		Step{"03-list", "", false},
		Step{"03-list-full", "", true},
		Step{"04-edit", fmt.Sprintf(`__vt.click("edit", %q)`, longTitle), false},
		Step{"", `__vt.click("save")`, false},
		Step{"05-search-empty", `__vt.fill("search", "存在しない語")`, false},
		Step{"", `__vt.fill("search", "")`, false},
		Step{"06-archive", `__vt.click("archive-view")`, false},
	)
}

// helpers は筋書きの操作と計測をページの中で行う関数。読み込み直しで消えるので、評価のたびに渡す。
// 操作は data-testid で表示中の要素を1つに定めてから行い、定まらなければ失敗する。
const helpers = `
var __visible = el => {
  const s = getComputedStyle(el);
  if (s.display === 'none' || s.visibility === 'hidden') return false;
  const r = el.getBoundingClientRect();
  return r.width > 0 && r.height > 0;
};
var __vt = {
  all(selector, root) { return [...(root || document).querySelectorAll(selector)].filter(__visible); },
  one(id, title) {
    let root = document;
    if (title) {
      const cards = this.all('[data-testid="card"]').filter(c => c.textContent.includes(title));
      if (cards.length !== 1) throw new Error('card "' + title + '": ' + cards.length + ' found');
      root = cards[0];
    }
    const found = this.all('[data-testid="' + id + '"]', root);
    if (found.length !== 1) throw new Error(id + (title ? ' in "' + title + '"' : '') + ': ' + found.length + ' found');
    return found[0];
  },
  click(id, title) { this.one(id, title).click(); },
  fill(id, value) {
    const el = this.one(id);
    el.focus();
    const proto = el instanceof HTMLTextAreaElement ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
    Object.getOwnPropertyDescriptor(proto, 'value').set.call(el, value);
    el.dispatchEvent(new Event('input', {bubbles: true}));
    el.dispatchEvent(new Event('change', {bubbles: true}));
  },
  metrics() {
    const overflow = Math.max(0, document.documentElement.scrollWidth - innerWidth);
    let small = 0, clipped = 0;
    for (const el of this.all('button, a[href], input:not([type="hidden"]), select, textarea, [role="button"]')) {
      const r = el.getBoundingClientRect();
      if (r.width < 24 || r.height < 24) small++;
    }
    for (const el of this.all('body *')) {
      const s = getComputedStyle(el);
      const hides = v => v === 'hidden' || v === 'clip';
      if (!hides(s.overflowX) && !hides(s.overflowY)) continue;
      if (!el.textContent.trim()) continue;
      if (el.scrollWidth > el.clientWidth + 1 || el.scrollHeight > el.clientHeight + 1) clipped++;
    }
    return {overflow_px: overflow, small_targets: small, clipped: clipped};
  },
};
`

// Metrics は1つの状態の決定論的な計測。
type Metrics struct {
	OverflowPx   int `json:"overflow_px"`   // 横にはみ出した幅（px）
	SmallTargets int `json:"small_targets"` // 24px に満たない操作要素の数
	Clipped      int `json:"clipped"`       // 文字が切れている要素の数
}

// Shot は撮った1枚。
type Shot struct {
	State    string  `json:"state"`
	Viewport string  `json:"viewport"`
	File     string  `json:"file"`
	Metrics  Metrics `json:"metrics"`
}

// Capture は撮影の結果。Errors は失敗した操作（以後の状態はそれまでの画面のまま撮る）。
type Capture struct {
	Shots  []Shot   `json:"shots"`
	Errors []string `json:"errors"`
}

// MetricTotals は全状態の計測を合わせたもの。
func (c Capture) MetricTotals() *evalutil.OrderedMap {
	var overflowShots, small, clipped int
	for _, s := range c.Shots {
		if s.Metrics.OverflowPx > 1 {
			overflowShots++
		}
		small += s.Metrics.SmallTargets
		clipped += s.Metrics.Clipped
	}
	m := evalutil.NewOrderedMap()
	m.Set("shots", len(c.Shots))
	m.Set("overflow_shots", overflowShots)
	m.Set("small_targets", small)
	m.Set("clipped", clipped)
	m.Set("capture_errors", len(c.Errors))
	return m
}

func fileURL(path string) string {
	return (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String()
}

// findChrome は Chrome を探す。見つからなければ Chromium を使う（task_board の検査と同じ）。
func findChrome() string {
	if path := os.Getenv("VISUAL_CHROME"); path != "" {
		return path
	}
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chrome", "chromium", "chromium-browser"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	return ""
}

// newBrowser は headless の Chrome を起動する。プロファイルは起動ごとに新しくなるので、
// localStorage は画面の幅ごとに空から始まる。--allow-file-access-from-files の理由は task_board の README にある。
func newBrowser() (context.Context, context.CancelFunc, error) {
	chrome := findChrome()
	if chrome == "" {
		return nil, nil, errors.New("Chrome が見つからない。VISUAL_CHROME で実行ファイルを指定する")
	}
	options := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.ExecPath(chrome), chromedp.NoSandbox,
		chromedp.Flag("disable-component-update", true), chromedp.Flag("allow-file-access-from-files", true),
		chromedp.Flag("hide-scrollbars", true), chromedp.Flag("font-render-hinting", "none"))
	allocator, cancelAllocator := chromedp.NewExecAllocator(context.Background(), options...)
	quiet := func(string, ...any) {}
	browser, cancelBrowser := chromedp.NewContext(allocator, chromedp.WithErrorf(quiet))
	if err := chromedp.Run(browser); err != nil {
		cancelBrowser()
		cancelAllocator()
		return nil, nil, err
	}
	return browser, func() { cancelBrowser(); cancelAllocator() }, nil
}

// settle は操作の後、描画が落ち着くまで待つ時間。
const settle = 250 * time.Millisecond

// CaptureWorkspace は workspace の index.html を一時ディレクトリに写して開き、筋書きどおりに操作して、
// 各状態を画面の幅ごとに out に PNG で撮る。
func CaptureWorkspace(workspace, out string) (Capture, error) {
	var result Capture
	if _, err := os.Stat(filepath.Join(workspace, "index.html")); err != nil {
		return result, fmt.Errorf("index.html がない: %w", err)
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return result, err
	}
	root, err := os.MkdirTemp("", "visual-")
	if err != nil {
		return result, err
	}
	defer os.RemoveAll(root)
	if err := evalutil.CopyTree(workspace, root, "shots", ".git"); err != nil {
		return result, err
	}
	page := fileURL(filepath.Join(root, "index.html"))
	for _, vp := range Viewports {
		shots, errs, err := captureViewport(page, vp, out)
		if err != nil {
			return result, err
		}
		result.Shots = append(result.Shots, shots...)
		result.Errors = append(result.Errors, errs...)
	}
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return result, err
	}
	if err := os.WriteFile(filepath.Join(out, "capture.json"), append(data, '\n'), 0o644); err != nil {
		return result, err
	}
	return result, os.WriteFile(filepath.Join(out, "states.md"), []byte(StatesMarkdown()), 0o644)
}

// StatesMarkdown は撮った状態の説明（評価者に渡す）。
func StatesMarkdown() string {
	var b strings.Builder
	b.WriteString("# 撮った状態\n\nファイル名は「状態-画面」。desktop は幅 1280px、mobile は幅 390px（2倍で撮影）。\n\n")
	for _, s := range States {
		fmt.Fprintf(&b, "- %s: %s\n", s.Name, s.Description)
	}
	return b.String()
}

func captureViewport(page string, vp Viewport, out string) ([]Shot, []string, error) {
	browser, cancel, err := newBrowser()
	if err != nil {
		return nil, nil, err
	}
	defer cancel()
	tab, cancelTab := chromedp.NewContext(browser)
	defer cancelTab()
	options := []chromedp.EmulateViewportOption{chromedp.EmulateScale(vp.Scale)}
	if vp.Mobile {
		options = append(options, chromedp.EmulateMobile, chromedp.EmulateTouch, chromedp.EmulatePortrait)
	}
	ctx, cancelTimeout := context.WithTimeout(tab, 2*time.Minute)
	defer cancelTimeout()
	// 前の撮影のデータが残らないよう、空にしてから読み込み直す。
	var ignored any
	if err := chromedp.Run(ctx, chromedp.EmulateViewport(vp.Width, vp.Height, options...),
		chromedp.Navigate(page), chromedp.Evaluate("localStorage.clear()", &ignored), chromedp.Reload(),
		chromedp.Sleep(settle)); err != nil {
		return nil, nil, fmt.Errorf("%s を開けない: %w", vp.Name, err)
	}
	var shots []Shot
	var errs []string
	for i, step := range Scenario() {
		if step.Action != "" {
			if err := chromedp.Run(ctx, chromedp.Evaluate(helpers+step.Action+";undefined", &ignored)); err != nil {
				errs = append(errs, fmt.Sprintf("%s: 手 %d（%s）: %v", vp.Name, i+1, step.Action, err))
			}
			if err := chromedp.Run(ctx, chromedp.Sleep(settle)); err != nil {
				return nil, nil, err
			}
		}
		if step.Shot == "" {
			continue
		}
		var metrics Metrics
		var png []byte
		shoot := chromedp.Tasks{chromedp.Evaluate(helpers+"__vt.metrics()", &metrics), chromedp.CaptureScreenshot(&png)}
		if step.Full {
			var height int64
			shoot = chromedp.Tasks{
				chromedp.Evaluate("Math.min(4000, Math.max(document.documentElement.scrollHeight, innerHeight))", &height),
				chromedp.ActionFunc(func(ctx context.Context) error {
					return chromedp.EmulateViewport(vp.Width, max(height, vp.Height), options...).Do(ctx)
				}),
				chromedp.Sleep(settle),
				chromedp.Evaluate(helpers+"__vt.metrics()", &metrics),
				chromedp.CaptureScreenshot(&png),
				chromedp.EmulateViewport(vp.Width, vp.Height, options...),
				chromedp.Sleep(settle),
			}
		}
		if err := chromedp.Run(ctx, shoot); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %s を撮れない: %v", vp.Name, step.Shot, err))
			continue
		}
		name := step.Shot + "-" + vp.Name + ".png"
		if err := os.WriteFile(filepath.Join(out, name), png, 0o644); err != nil {
			return nil, nil, err
		}
		shots = append(shots, Shot{step.Shot, vp.Name, name, metrics})
	}
	return shots, errs, nil
}

// captureCommand は作業者に渡す board-capture の実体。作業ディレクトリを撮り、撮った画像の一覧を出す。
// --hidden では画像の場所を出さない（撮影のみの群。画像は評価用に残すが、作業者には開かせない）。
func captureCommand(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: visual capture WORKSPACE OUT [--hidden]")
	}
	hidden := len(args) > 2 && args[2] == "--hidden"
	result, err := CaptureWorkspace(args[0], args[1])
	if err != nil {
		return err
	}
	if hidden {
		fmt.Printf("%d 枚の画面を書き出した（この作業では画像を開けない）。\n", len(result.Shots))
	} else {
		fmt.Printf("%d 枚の画面を書き出した。状態の説明は %s にある。\n", len(result.Shots),
			filepath.Join(args[1], "states.md"))
		for _, s := range result.Shots {
			fmt.Println(filepath.Join(args[1], s.File))
		}
	}
	if len(result.Errors) > 0 {
		fmt.Println("失敗した操作（以後の状態は、それまでの画面のまま撮った）:")
		for _, e := range result.Errors {
			fmt.Println("  " + e)
		}
	}
	return nil
}
