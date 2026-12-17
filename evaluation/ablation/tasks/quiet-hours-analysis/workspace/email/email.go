// Package email はメール通知を送る。メールは停止時間帯の対象外。
package email

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"example.com/notifier/prefs"
	"example.com/notifier/render"
)

// Sender はメールを1通送る。
type Sender interface {
	SendMail(to, subject, body string) error
}

// ErrOptedOut は会員がメールを受け取らない設定にしていることを表す。
var ErrOptedOut = errors.New("email: user opted out")

// Mailer は会員の設定に従ってメールを送る。
type Mailer struct {
	Prefs     prefs.Store
	Sender    Sender
	Templates *render.Templates
	// From は差出人。
	From string
}

// Send は会員にテンプレートの文面でメールを送る。
func (m *Mailer) Send(userID, template string, data map[string]string) error {
	p, err := m.Prefs.Get(userID)
	if err != nil {
		return err
	}
	if !p.EmailOptIn {
		return ErrOptedOut
	}
	if _, err := mail.ParseAddress(p.Email); err != nil {
		return fmt.Errorf("email: invalid address for %s: %w", userID, err)
	}
	subject, body, err := m.Templates.Render(template, p.Language, data)
	if err != nil {
		return err
	}
	return m.Sender.SendMail(p.Email, strings.TrimSpace(subject), body)
}
