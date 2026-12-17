package jobqueue

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Schema は jobs テーブルの定義。
const Schema = `
CREATE TABLE jobs (
  id           bigserial PRIMARY KEY,
  kind         text        NOT NULL,
  payload      jsonb       NOT NULL,
  state        text        NOT NULL DEFAULT 'ready', -- ready, leased, done, dead
  attempt      int         NOT NULL DEFAULT 1,
  max_attempts int         NOT NULL,
  run_at       timestamptz NOT NULL DEFAULT now(),
  leased_by    text,
  lease_until  timestamptz,
  last_error   text
);`

// SQLStore は本番の Store。
type SQLStore struct{ DB *sql.DB }

func (s *SQLStore) Enqueue(ctx context.Context, kind string, payload []byte, maxAttempts int) (int64, error) {
	var id int64
	err := s.DB.QueryRowContext(ctx,
		`INSERT INTO jobs (kind, payload, max_attempts) VALUES ($1, $2, $3) RETURNING id`,
		kind, payload, maxAttempts).Scan(&id)
	return id, err
}

func (s *SQLStore) Lease(ctx context.Context, workerID string, d time.Duration) (*Job, error) {
	var j Job
	err := s.DB.QueryRowContext(ctx, `
UPDATE jobs SET state = 'leased', leased_by = $1, lease_until = now() + $2 * interval '1 second'
WHERE id = (
  SELECT id FROM jobs
  WHERE (state = 'ready' AND run_at <= now()) OR (state = 'leased' AND lease_until <= now())
  ORDER BY id FOR UPDATE SKIP LOCKED LIMIT 1)
RETURNING id, kind, payload, attempt, max_attempts`, workerID, d.Seconds()).
		Scan(&j.ID, &j.Kind, &j.Payload, &j.Attempt, &j.MaxAttempts)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func (s *SQLStore) Complete(ctx context.Context, id int64) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE jobs SET state = 'done' WHERE id = $1`, id)
	return err
}

func (s *SQLStore) Retry(ctx context.Context, id int64, at time.Time, reason string) error {
	_, err := s.DB.ExecContext(ctx,
		`UPDATE jobs SET state = 'ready', attempt = attempt + 1, run_at = $2, last_error = $3 WHERE id = $1`,
		id, at, reason)
	return err
}

func (s *SQLStore) Dead(ctx context.Context, id int64, reason string) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE jobs SET state = 'dead', last_error = $2 WHERE id = $1`, id, reason)
	return err
}
