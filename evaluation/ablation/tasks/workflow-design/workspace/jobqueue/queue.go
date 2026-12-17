// Package jobqueue は、PostgreSQL の jobs テーブルを使うジョブキュー。
//
// 配送は少なくとも1回。ワーカーはジョブをリースして実行し、リースの期限までに
// Complete、Retry、Dead のどれも呼ばなかったジョブ（ワーカーが落ちた場合など）は、
// 期限が過ぎるとほかのワーカーが再びリースできる。
package jobqueue

import (
	"context"
	"fmt"
	"time"
)

// Job はリースしたジョブ。
type Job struct {
	ID          int64
	Kind        string
	Payload     []byte
	Attempt     int // 1 から始まる実行回数
	MaxAttempts int
}

// Store はジョブの保存先。本番は SQLStore、テストは MemStore を使う。
type Store interface {
	Enqueue(ctx context.Context, kind string, payload []byte, maxAttempts int) (int64, error)
	// Lease は実行できるジョブを1件取り出し、d の間ほかのワーカーから見えなくする。なければ nil を返す。
	Lease(ctx context.Context, workerID string, d time.Duration) (*Job, error)
	Complete(ctx context.Context, id int64) error
	// Retry は Attempt を1増やし、at 以降に再びリースできるようにする。
	Retry(ctx context.Context, id int64, at time.Time, reason string) error
	// Dead は再試行をやめ、ジョブを dead にする。
	Dead(ctx context.Context, id int64, reason string) error
}

// Handler はジョブを処理する。エラーを返すと再試行される。
type Handler func(ctx context.Context, job *Job) error

// Worker はジョブをリースして種類ごとの Handler に渡す。
type Worker struct {
	Store    Store
	Handlers map[string]Handler
	ID       string
	Lease    time.Duration                   // 既定は5分
	Backoff  func(attempt int) time.Duration // 既定は attempt × 30秒
	Now      func() time.Time
}

// RunOnce はジョブを1件処理する。処理するジョブがなければ false を返す。
func (w *Worker) RunOnce(ctx context.Context) (bool, error) {
	lease := w.Lease
	if lease == 0 {
		lease = 5 * time.Minute
	}
	job, err := w.Store.Lease(ctx, w.ID, lease)
	if err != nil || job == nil {
		return false, err
	}
	handler, ok := w.Handlers[job.Kind]
	if !ok {
		return true, w.Store.Dead(ctx, job.ID, fmt.Sprintf("no handler for %q", job.Kind))
	}
	jobCtx, cancel := context.WithTimeout(ctx, lease)
	defer cancel()
	if err := handler(jobCtx, job); err != nil {
		if job.Attempt >= job.MaxAttempts {
			return true, w.Store.Dead(ctx, job.ID, err.Error())
		}
		return true, w.Store.Retry(ctx, job.ID, w.now().Add(w.backoff(job.Attempt)), err.Error())
	}
	return true, w.Store.Complete(ctx, job.ID)
}

func (w *Worker) now() time.Time {
	if w.Now != nil {
		return w.Now()
	}
	return time.Now()
}

func (w *Worker) backoff(attempt int) time.Duration {
	if w.Backoff != nil {
		return w.Backoff(attempt)
	}
	return time.Duration(attempt) * 30 * time.Second
}
