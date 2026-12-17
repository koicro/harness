// Package chat は社内チャットのクライアント。
package chat

import "context"

// Client はチャットの API。
type Client interface {
	// Invite はメールアドレスをワークスペースに招待する。招待済みのアドレスには何もせず nil を返す。
	Invite(ctx context.Context, email string) error
}
