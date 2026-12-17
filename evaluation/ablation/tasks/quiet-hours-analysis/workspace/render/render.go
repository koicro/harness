// Package render は通知文面のテンプレートを言語ごとに持つ。
package render

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"
)

// Templates は名前と言語ごとのテンプレート。
type Templates struct {
	set map[string]*template.Template
}

var builtin = map[string]string{
	"digest/ja":  "今週のお知らせ\n---\n{{.Summary}}\n",
	"digest/en":  "Your weekly summary\n---\n{{.Summary}}\n",
	"welcome/ja": "ようこそ\n---\n{{.Name}} さん、登録ありがとうございます。\n",
	"welcome/en": "Welcome\n---\nThanks for joining, {{.Name}}.\n",
}

// Builtin は組み込みのテンプレートを返す。
func Builtin() *Templates {
	t := &Templates{set: map[string]*template.Template{}}
	for key, text := range builtin {
		t.set[key] = template.Must(template.New(key).Option("missingkey=error").Parse(text))
	}
	return t
}

// Render は件名と本文を返す。言語のテンプレートがなければ日本語を使う。
// テンプレートは「件名\n---\n本文」の形で書く。
func (t *Templates) Render(name, lang string, data map[string]string) (subject, body string, err error) {
	tpl, ok := t.set[name+"/"+lang]
	if !ok {
		tpl, ok = t.set[name+"/ja"]
	}
	if !ok {
		return "", "", fmt.Errorf("render: unknown template %q", name)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		return "", "", err
	}
	subject, body, found := strings.Cut(buf.String(), "\n---\n")
	if !found {
		return "", "", fmt.Errorf("render: template %q has no subject separator", name)
	}
	return subject, body, nil
}
