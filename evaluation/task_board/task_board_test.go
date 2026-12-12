package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func browserForTest(t *testing.T) context.Context {
	t.Helper()
	if findChrome() == "" {
		t.Skip("Chrome がない")
	}
	browser, cancel, err := NewBrowser("")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cancel)
	return browser
}

const fixture = `<!doctype html>
<div data-testid="card">Alpha <button data-testid="pin" aria-pressed="false">pin</button></div>
<div data-testid="card" style="display:none">Hidden Beta</div>
<div data-testid="card">beta  CARD <button data-testid="pin" aria-pressed="false">pin</button></div>
<input data-testid="title" value="old">
<button data-testid="save" disabled>save</button>
<p id="log"></p>
<script>
  for (const pin of document.querySelectorAll('[data-testid="pin"]'))
    pin.addEventListener('click', () => pin.setAttribute('aria-pressed', 'true'));
  const title = document.querySelector('[data-testid="title"]');
  title.addEventListener('input', () => {
    document.getElementById('log').textContent += '[' + title.value + ']';
    document.querySelector('[data-testid="save"]').disabled = title.value.trim() === '';
  });
</script>`

func TestLocatorSemantics(t *testing.T) {
	browser := browserForTest(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(fixture), 0o644); err != nil {
		t.Fatal(err)
	}
	Timeout = time.Second
	t.Cleanup(func() { Timeout = 5 * time.Second })
	tab, cancel := chromedp.NewContext(browser)
	defer cancel()
	page := &Page{tab}
	if err := page.Goto(fileURL(filepath.Join(dir, "index.html"))); err != nil {
		t.Fatal(err)
	}
	cards := page.CSS(`[data-testid="card"]`).Visible()
	if err := cards.ExpectCount(2); err != nil {
		t.Error("visible filter:", err)
	}
	// has_text は大文字小文字と空白の違いを無視する。
	if err := cards.HasText("BETA card").ExpectCount(1); err != nil {
		t.Error("has_text:", err)
	}
	if err := cards.First().ExpectContainText("Alpha"); err != nil {
		t.Error("first:", err)
	}
	if text, err := cards.Last().InnerText(); err != nil || !strings.Contains(text, "beta") {
		t.Errorf("last inner text %q, %v", text, err)
	}
	// 2つ以上に当たる操作は待たずに失敗する。
	started := time.Now()
	var strict strictError
	if err := page.TestID("pin").Click(); !errors.As(err, &strict) || time.Since(started) > 500*time.Millisecond {
		t.Errorf("strict mode: %v after %s", err, time.Since(started))
	}
	if err := cards.HasText("beta").TestID("pin").Click(); err != nil {
		t.Fatal(err)
	}
	if err := cards.HasText("beta").TestID("pin").ExpectAttribute("aria-pressed", "true"); err != nil {
		t.Error("click:", err)
	}
	if err := cards.HasText("alpha").TestID("pin").ExpectAttribute("aria-pressed", "false"); err != nil {
		t.Error("other card:", err)
	}
	if enabled, err := page.TestID("save").IsEnabled(); err != nil || enabled {
		t.Errorf("save enabled=%v err=%v", enabled, err)
	}
	if err := page.TestID("title").Fill("New"); err != nil {
		t.Fatal(err)
	}
	if enabled, _ := page.TestID("save").IsEnabled(); !enabled {
		t.Error("input event did not enable save")
	}
	if err := page.TestID("title").Fill(""); err != nil {
		t.Fatal(err)
	}
	if err := page.CSS("#log").ExpectContainText("[New][]"); err != nil {
		t.Error("fill events:", err)
	}
	if visible, err := page.TestID("missing").IsVisible(); err != nil || visible {
		t.Errorf("missing visible=%v err=%v", visible, err)
	}
	if err := page.TestID("missing").Click(); err == nil {
		t.Error("click on a missing element succeeded")
	}
}

// TestReloadKeepsLocalStorage は、file:// のページを読み込み直しても localStorage が見えることを確かめる。
// NewBrowser が --allow-file-access-from-files を付けないと、読み込みの1割ほどで空になり、このテストが落ちる。
func TestReloadKeepsLocalStorage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "index.html")
	page := `<!doctype html><script>document.title = localStorage.getItem("k") || "EMPTY"</script>`
	if err := os.WriteFile(path, []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}
	tab, cancel := chromedp.NewContext(browserForTest(t))
	defer cancel()
	if err := chromedp.Run(tab, chromedp.Navigate(fileURL(path)), chromedp.Evaluate(`localStorage.setItem("k", "kept")`, nil)); err != nil {
		t.Fatal(err)
	}
	empty := 0
	const loads = 40
	for i := 0; i < loads; i++ {
		var title string
		if err := chromedp.Run(tab, chromedp.Reload(), chromedp.Title(&title)); err != nil {
			t.Fatal(err)
		}
		if title != "kept" {
			empty++
		}
	}
	if empty > 0 {
		t.Errorf("localStorage was empty on %d of %d reloads", empty, loads)
	}
}

// TestSubmissions は記録した提出物を検査する。
func TestSubmissions(t *testing.T) {
	for _, arm := range []string{"control", "harness"} {
		for _, opts := range []Options{
			{Workspace: filepath.Join(arm, "original")},
			{Workspace: filepath.Join(arm, "changed"), Changed: true},
			{Workspace: filepath.Join(arm, "changed"), Changed: true, UpgradeFrom: filepath.Join(arm, "original")},
		} {
			err := Check(browserForTest(t), opts, func(string) {})
			// ハーネスなしの提出物は、保管中のカードの操作が欠けている。
			want := error(nil)
			if arm == "control" {
				want = ErrArchiveActions
			}
			if !errors.Is(err, want) {
				t.Errorf("%+v: %v, want %v", opts, err, want)
			}
		}
	}
}
