// Package push はプッシュ通知の配信事業者への送信を抽象化する。
package push

import (
	"context"
	"errors"
)

// Message は端末に表示する通知。
type Message struct {
	Title string
	Body  string
	// Data はアプリが受け取る付加情報。
	Data map[string]string
}

// ErrTemporary は時間をおけば成功しうる失敗（配信事業者の混雑など）を表す。
var ErrTemporary = errors.New("push: temporary failure")

// ErrInvalidToken は端末の登録が無効になっていることを表す。
var ErrInvalidToken = errors.New("push: invalid device token")

// Transport は端末1台に通知を送る。
type Transport interface {
	Send(ctx context.Context, deviceToken string, m Message) error
}
