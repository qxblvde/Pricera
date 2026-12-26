package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/qxblvde/Pricera/internal/application"
)

func (r *Repository) Counts(ctx context.Context) (pending, dead int64, err error) {
	err = r.db.QueryRow(ctx, `SELECT count(*) FILTER(WHERE dead_lettered_at IS NULL),count(dead_lettered_at) FROM outbox_messages WHERE processed_at IS NULL`).Scan(&pending, &dead)
	return
}

func (r *Repository) Claim(ctx context.Context) (application.Envelope, error) {
	m := application.Envelope{ClaimID: uuid.NewString()}
	err := r.db.QueryRow(ctx, `UPDATE outbox_messages SET claim_id=$1,claimed_at=now() WHERE id=(
 SELECT id FROM outbox_messages candidate WHERE processed_at IS NULL AND dead_lettered_at IS NULL
 AND next_attempt_at<=now() AND (claimed_at IS NULL OR claimed_at<now()-interval '1 minute')
 AND NOT EXISTS (
   SELECT 1 FROM outbox_messages prior
   WHERE prior.processed_at IS NULL AND prior.dead_lettered_at IS NULL
   AND prior.payload->>'productId'=candidate.payload->>'productId'
   AND coalesce((prior.payload->>'revision')::bigint,0)<coalesce((candidate.payload->>'revision')::bigint,0)
 )
 ORDER BY next_attempt_at,id FOR UPDATE SKIP LOCKED LIMIT 1) RETURNING id,payload,attempts`, m.ClaimID).Scan(&m.ID, &m.Payload, &m.Attempts)
	return m, translate(err)
}

func checkLease(tag pgconn.CommandTag, err error) error {
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errors.New("outbox lease lost")
	}
	return nil
}

func (r *Repository) Complete(ctx context.Context, m application.Envelope) error {
	return checkLease(r.db.Exec(ctx, `UPDATE outbox_messages SET processed_at=now(),claimed_at=NULL,claim_id=NULL,last_error=NULL WHERE id=$1 AND claim_id=$2`, m.ID, m.ClaimID))
}

func (r *Repository) Fail(ctx context.Context, m application.Envelope, reason string, delay time.Duration, dead bool) error {
	return checkLease(r.db.Exec(ctx, `UPDATE outbox_messages SET attempts=attempts+1,last_error=$3,
 next_attempt_at=now()+$4::double precision*interval '1 second',
 dead_lettered_at=CASE WHEN $5::boolean THEN now() END,claimed_at=NULL,claim_id=NULL
 WHERE id=$1 AND claim_id=$2`, m.ID, m.ClaimID, reason, delay.Seconds(), dead))
}
