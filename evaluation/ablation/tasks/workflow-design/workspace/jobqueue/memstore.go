package jobqueue

import (
	"context"
	"sync"
	"time"
)

// MemStore はテスト用の Store。
type MemStore struct {
	mu   sync.Mutex
	next int64
	jobs map[int64]*memJob
	Now  func() time.Time
}

type memJob struct {
	job        Job
	state      string // ready, leased, done, dead
	runAt      time.Time
	leaseUntil time.Time
	lastError  string
}

func (s *MemStore) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *MemStore) Enqueue(_ context.Context, kind string, payload []byte, maxAttempts int) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.jobs == nil {
		s.jobs = map[int64]*memJob{}
	}
	s.next++
	s.jobs[s.next] = &memJob{job: Job{ID: s.next, Kind: kind, Payload: payload, Attempt: 1, MaxAttempts: maxAttempts}, state: "ready"}
	return s.next, nil
}

func (s *MemStore) Lease(_ context.Context, _ string, d time.Duration) (*Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	for id := int64(1); id <= s.next; id++ {
		j := s.jobs[id]
		if j == nil {
			continue
		}
		expired := j.state == "leased" && !now.Before(j.leaseUntil)
		if (j.state == "ready" && !now.Before(j.runAt)) || expired {
			j.state, j.leaseUntil = "leased", now.Add(d)
			job := j.job
			return &job, nil
		}
	}
	return nil, nil
}

func (s *MemStore) Complete(_ context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs[id].state = "done"
	return nil
}

func (s *MemStore) Retry(_ context.Context, id int64, at time.Time, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	j := s.jobs[id]
	j.state, j.runAt, j.lastError = "ready", at, reason
	j.job.Attempt++
	return nil
}

func (s *MemStore) Dead(_ context.Context, id int64, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	j := s.jobs[id]
	j.state, j.lastError = "dead", reason
	return nil
}

// State はジョブの状態を返す（テスト用）。
func (s *MemStore) State(id int64) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.jobs[id].state
}
