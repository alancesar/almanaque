package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"almanaque/internal/database/entity"
	"almanaque/pkg/apperr"
	"almanaque/pkg/job"

	"github.com/jmoiron/sqlx"
)

// SaveFailedEvent parks an event whose handler exhausted its retries; the same
// event failing again in the same handler is ignored.
func (p Postgres) SaveFailedEvent(ctx context.Context, e job.FailedEvent) error {
	metadata := []byte("{}")

	if len(e.Metadata) > 0 {
		var err error
		if metadata, err = json.Marshal(e.Metadata); err != nil {
			return err
		}
	}

	_, err := p.db.ExecContext(ctx, `
		INSERT INTO failed_event (event_id, event_type, handler, metadata, payload, reason, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, now())
		ON CONFLICT (event_id, handler) DO NOTHING`,
		e.EventID, e.EventType, e.Handler, string(metadata), e.Payload, e.Reason)

	return err
}

// ListFailedEvents returns the newest limit parked events and how many there
// are in all.
func (p Postgres) ListFailedEvents(ctx context.Context, limit uint) (job.FailedEvents, error) {
	var parked job.FailedEvents
	if err := p.db.GetContext(ctx, &parked.Total, `SELECT COUNT(*) FROM failed_event`); err != nil {
		return job.FailedEvents{}, err
	}

	var rows []entity.FailedEvent
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT * FROM failed_event ORDER BY created_at DESC, event_id, handler LIMIT $1`, limit); err != nil {
		return job.FailedEvents{}, err
	}

	parked.Events = make([]job.FailedEvent, 0, len(rows))

	for _, row := range rows {
		event, err := row.ToDomain()
		if err != nil {
			return job.FailedEvents{}, err
		}

		parked.Events = append(parked.Events, event)
	}

	return parked, nil
}

// TakeFailedEvent hands the parked event to publish and removes it once publish
// succeeds. The row stays locked meanwhile, so two calls for the same event
// publish it once: the second finds nothing and returns apperr.ErrRecordNotFound.
func (p Postgres) TakeFailedEvent(ctx context.Context, eventID, handler string, publish func(job.FailedEvent) error) error {
	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		var row entity.FailedEvent

		err := tx.GetContext(ctx, &row, `
			SELECT * FROM failed_event WHERE event_id = $1 AND handler = $2 FOR UPDATE`, eventID, handler)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: failed event %s", apperr.ErrRecordNotFound, eventID)
		}

		if err != nil {
			return err
		}

		event, err := row.ToDomain()
		if err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx, `
			DELETE FROM failed_event WHERE event_id = $1 AND handler = $2`, eventID, handler); err != nil {
			return err
		}

		return publish(event)
	})
}

// DeleteFailedEvent removes a parked event; one that does not exist returns
// apperr.ErrRecordNotFound.
func (p Postgres) DeleteFailedEvent(ctx context.Context, eventID, handler string) error {
	result, err := p.db.ExecContext(ctx, `
		DELETE FROM failed_event WHERE event_id = $1 AND handler = $2`, eventID, handler)
	if err != nil {
		return err
	}

	deleted, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if deleted == 0 {
		return fmt.Errorf("%w: failed event %s", apperr.ErrRecordNotFound, eventID)
	}

	return nil
}
