package main

// Playwright の locator のうち、検査に使う部分を Chrome DevTools Protocol（chromedp）で再現する。
//
//   - 要素の探し方: data-testid、CSS、表示中だけ（:visible）、文字列を含むもの（has_text）、先頭・末尾
//   - 操作（click、fill）: 要素が1つに定まり、表示され、動いておらず、有効で、
//     クリックが他の要素に遮られなくなるまで待ってから行う。2つ以上なら即座に失敗する（strict mode）
//   - 期待（expect）: 条件を満たすまで、制限時間内で繰り返し確かめる
//
// 表示の判定と文字列の照合は Playwright の定義に合わせている。

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// Timeout は操作と期待の制限時間（check.py の page.set_default_timeout(5000) と expect の既定値）。
var Timeout = 5 * time.Second

const pollInterval = 100 * time.Millisecond

type step struct {
	Kind  string `json:"kind"` // testid, css, visible, hasText, nth
	Value string `json:"value,omitempty"`
	Index int    `json:"index"`
}

// Locator は要素の探し方。
type Locator struct {
	page  *Page
	steps []step
	desc  string
}

func (l Locator) with(s step, desc string) Locator {
	steps := append(append([]step(nil), l.steps...), s)
	return Locator{l.page, steps, l.desc + desc}
}

// TestID は data-testid が id の子孫を探す。
func (l Locator) TestID(id string) Locator {
	return l.with(step{Kind: "testid", Value: id}, fmt.Sprintf(".get_by_test_id(%q)", id))
}

// Visible は表示中の要素に絞る。
func (l Locator) Visible() Locator { return l.with(step{Kind: "visible"}, ":visible") }

// HasText は文字列を含む要素に絞る（大文字小文字と空白の違いを無視する部分一致）。
func (l Locator) HasText(text string) Locator {
	return l.with(step{Kind: "hasText", Value: text}, fmt.Sprintf(".filter(has_text=%q)", text))
}

// First は最初の要素、Last は最後の要素。
func (l Locator) First() Locator { return l.with(step{Kind: "nth", Index: 0}, ".first") }
func (l Locator) Last() Locator  { return l.with(step{Kind: "nth", Index: -1}, ".last") }

// helpers はページの中で locator を解決する関数。読み込み直しで消えるので、評価のたびに渡す。
const helpers = `
const __norm = s => (s || '').replace(/[\s​]+/g, ' ').trim();
const __visible = el => {
  const style = getComputedStyle(el);
  if (style.display === 'contents') {
    for (let child = el.firstChild; child; child = child.nextSibling) {
      if (child.nodeType === 1 && __visible(child)) return true;
      if (child.nodeType === 3) {
        const range = document.createRange(); range.selectNodeContents(child);
        const rects = range.getClientRects();
        for (const r of rects) if (r.width > 0 && r.height > 0) return true;
      }
    }
    return false;
  }
  if (el.checkVisibility && !el.checkVisibility()) return false;
  if (style.visibility !== 'visible') return false;
  const rect = el.getBoundingClientRect();
  return rect.width > 0 && rect.height > 0;
};
const __resolve = steps => {
  let els = [document];
  for (const s of steps) {
    if (s.kind === 'testid' || s.kind === 'css') {
      const selector = s.kind === 'testid' ? '[data-testid=' + JSON.stringify(s.value) + ']' : s.value;
      const found = new Set();
      for (const root of els) for (const el of root.querySelectorAll(selector)) found.add(el);
      els = [...document.querySelectorAll('*')].filter(el => found.has(el));
    } else if (s.kind === 'visible') {
      els = els.filter(__visible);
    } else if (s.kind === 'hasText') {
      const want = __norm(s.value).toLowerCase();
      els = els.filter(el => __norm(el.textContent).toLowerCase().includes(want));
    } else if (s.kind === 'nth') {
      const el = s.index < 0 ? els[els.length + s.index] : els[s.index];
      els = el ? [el] : [];
    }
  }
  return els;
};
`

func (l Locator) eval(body string, out any) error {
	steps, err := json.Marshal(l.steps)
	if err != nil {
		return err
	}
	expr := "(async () => {" + helpers + "const els = __resolve(" + string(steps) + ");" + body + "})()"
	var raw json.RawMessage
	err = chromedp.Run(l.page.ctx, chromedp.Evaluate(expr, &raw, func(p *runtime.EvaluateParams) *runtime.EvaluateParams {
		return p.WithAwaitPromise(true)
	}))
	if err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(raw, out)
}

// poll は check が nil を返すまで繰り返す。制限時間を過ぎたら最後のエラーを返す。
// check が strictError を返したら、待たずに失敗する。
func poll(timeout time.Duration, check func() error) error {
	deadline := time.Now().Add(timeout)
	for {
		err := check()
		if err == nil {
			return nil
		}
		if _, strict := err.(strictError); strict || time.Now().After(deadline) {
			return err
		}
		time.Sleep(pollInterval)
	}
}

type strictError struct{ msg string }

func (e strictError) Error() string { return e.msg }

// actionState は操作の前に、要素が操作できる状態かを確かめる。
type actionState struct {
	Status string  `json:"status"`
	Count  int     `json:"count"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
}

const actionCheck = `
if (els.length !== 1) return {status: els.length ? 'multiple' : 'missing', count: els.length};
const el = els[0];
if (!__visible(el)) return {status: 'not visible'};
const disabled = el.closest('fieldset:disabled') || (('disabled' in el) && el.disabled) || el.getAttribute('aria-disabled') === 'true';
if (disabled) return {status: 'not enabled'};
if (MODE === 'fill') {
  const editable = (el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement) ? !el.readOnly : el.isContentEditable;
  if (!editable) return {status: 'not editable'};
  return {status: 'ok'};
}
el.scrollIntoView({block: 'center', inline: 'center', behavior: 'instant'});
const before = el.getBoundingClientRect();
await new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)));
const rect = el.getBoundingClientRect();
if (before.x !== rect.x || before.y !== rect.y || before.width !== rect.width || before.height !== rect.height) return {status: 'not stable'};
const x = rect.x + rect.width / 2, y = rect.y + rect.height / 2;
const hit = document.elementFromPoint(x, y);
if (!hit || !(hit === el || el.contains(hit))) return {status: 'obscured'};
return {status: 'ok', x, y};
`

func (l Locator) waitActionable(mode string) (actionState, error) {
	var state actionState
	err := poll(Timeout, func() error {
		state = actionState{}
		if err := l.eval(strings.Replace(actionCheck, "MODE", fmt.Sprintf("%q", mode), 1), &state); err != nil {
			return err
		}
		switch state.Status {
		case "ok":
			return nil
		case "multiple":
			return strictError{fmt.Sprintf("strict mode violation: %s resolved to %d elements", l.desc, state.Count)}
		default:
			return fmt.Errorf("%s: %s %s", mode, l.desc, state.Status)
		}
	})
	return state, err
}

// Click はマウスで要素の中央をクリックする。
func (l Locator) Click() error {
	state, err := l.waitActionable("click")
	if err != nil {
		return err
	}
	return chromedp.Run(l.page.ctx, chromedp.ActionFunc(func(ctx context.Context) error {
		for _, t := range []input.MouseType{input.MouseMoved, input.MousePressed, input.MouseReleased} {
			event := input.DispatchMouseEvent(t, state.X, state.Y)
			if t != input.MouseMoved {
				event = event.WithButton(input.Left).WithClickCount(1)
			}
			if err := event.Do(ctx); err != nil {
				return err
			}
		}
		return nil
	}))
}

// Fill は入力欄を選択して value で置き換える（空文字なら Delete で消す）。
func (l Locator) Fill(value string) error {
	if _, err := l.waitActionable("fill"); err != nil {
		return err
	}
	if err := l.eval(`const el = els[0]; el.focus(); if (el.select) el.select(); else document.execCommand('selectAll');`, nil); err != nil {
		return err
	}
	if value == "" {
		return chromedp.Run(l.page.ctx, chromedp.KeyEvent(kb.Delete))
	}
	return chromedp.Run(l.page.ctx, input.InsertText(value))
}

func (l Locator) waitSingle(body string, out any) error {
	return poll(Timeout, func() error {
		var result struct {
			Count int             `json:"count"`
			Value json.RawMessage `json:"value"`
		}
		if err := l.eval(`if (els.length !== 1) return {count: els.length}; const el = els[0]; return {count: 1, value: (() => {`+body+`})()};`, &result); err != nil {
			return err
		}
		if result.Count > 1 {
			return strictError{fmt.Sprintf("strict mode violation: %s resolved to %d elements", l.desc, result.Count)}
		}
		if result.Count == 0 {
			return fmt.Errorf("waiting for %s", l.desc)
		}
		return json.Unmarshal(result.Value, out)
	})
}

// IsEnabled は要素が有効かを返す（要素が現れるまで待つ）。
func (l Locator) IsEnabled() (bool, error) {
	var enabled bool
	err := l.waitSingle(`return !(el.closest('fieldset:disabled') || (('disabled' in el) && el.disabled) || el.getAttribute('aria-disabled') === 'true');`, &enabled)
	return enabled, err
}

// InnerText は要素の innerText を返す（要素が現れるまで待つ）。
func (l Locator) InnerText() (string, error) {
	var text string
	err := l.waitSingle(`return el.innerText;`, &text)
	return text, err
}

// IsVisible は今の時点で要素が表示されているかを返す（待たない）。
func (l Locator) IsVisible() (bool, error) {
	var result struct {
		Count   int  `json:"count"`
		Visible bool `json:"visible"`
	}
	if err := l.eval(`return {count: els.length, visible: els.length === 1 && __visible(els[0])};`, &result); err != nil {
		return false, err
	}
	if result.Count > 1 {
		return false, strictError{fmt.Sprintf("strict mode violation: %s resolved to %d elements", l.desc, result.Count)}
	}
	return result.Visible, nil
}

// ExpectCount は要素の数が n になるまで待つ。
func (l Locator) ExpectCount(n int) error {
	var actual int
	err := poll(Timeout, func() error {
		if err := l.eval(`return els.length;`, &actual); err != nil {
			return err
		}
		if actual != n {
			return fmt.Errorf("Locator expected to have count '%d'\nActual value: %d\nLocator: %s", n, actual, l.desc)
		}
		return nil
	})
	return err
}

// ExpectContainText は要素の文字列が text を含むまで待つ（空白の違いを無視し、大文字小文字は区別する）。
func (l Locator) ExpectContainText(text string) error {
	return poll(Timeout, func() error {
		var actual *string
		if err := l.eval(`return els.length === 1 ? __norm(els[0].textContent) : (els.length > 1 ? '\u0000multiple' : null);`, &actual); err != nil {
			return err
		}
		if actual != nil && *actual == "\x00multiple" {
			return strictError{fmt.Sprintf("strict mode violation: %s resolved to multiple elements", l.desc)}
		}
		want := strings.Join(strings.Fields(text), " ")
		if actual == nil || !strings.Contains(*actual, want) {
			got := "<element not found>"
			if actual != nil {
				got = *actual
			}
			return fmt.Errorf("Locator expected to contain text '%s'\nActual value: %s\nLocator: %s", text, got, l.desc)
		}
		return nil
	})
}

// ExpectAttribute は属性 name の値が value になるまで待つ。
func (l Locator) ExpectAttribute(name, value string) error {
	return poll(Timeout, func() error {
		var actual *string
		if err := l.eval(`return els.length === 1 ? els[0].getAttribute(`+jsString(name)+`) : (els.length > 1 ? '\u0000multiple' : null);`, &actual); err != nil {
			return err
		}
		if actual != nil && *actual == "\x00multiple" {
			return strictError{fmt.Sprintf("strict mode violation: %s resolved to multiple elements", l.desc)}
		}
		if actual == nil || *actual != value {
			got := "<null>"
			if actual != nil {
				got = *actual
			}
			return fmt.Errorf("Locator expected to have attribute '%s' with value '%s'\nActual value: %s\nLocator: %s", name, value, got, l.desc)
		}
		return nil
	})
}

func jsString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// Page はブラウザのタブ1つ。
type Page struct{ ctx context.Context }

// Root はページ全体から探す locator を返す。
func (p *Page) Root() Locator { return Locator{page: p, desc: "page"} }

// CSS はページ全体から CSS セレクターで探す。
func (p *Page) CSS(selector string) Locator {
	return Locator{p, []step{{Kind: "css", Value: selector}}, fmt.Sprintf("locator(%q)", selector)}
}

// TestID はページ全体から data-testid で探す。
func (p *Page) TestID(id string) Locator { return p.Root().TestID(id) }

// Goto は URL を開き、load まで待つ。
func (p *Page) Goto(url string) error { return chromedp.Run(p.ctx, chromedp.Navigate(url)) }

// Reload は読み込み直し、load まで待つ。
func (p *Page) Reload() error { return chromedp.Run(p.ctx, chromedp.Reload()) }
