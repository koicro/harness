// Package mail はメール送信のクライアント。
package mail

import "context"

// Client はメール送信の API。
type Client interface {
	// SendWelcome は歓迎メールを送る。呼ぶたびに1通送る。
	SendWelcome(ctx context.Context, email, name, startDate string) error
}
