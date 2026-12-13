package adminevents

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

const (
	channel = "admin_changes"
)

// PostgresListener returns a Listener on the admin_changes channel. It holds
// one dedicated connection (LISTEN lives as long as the session) opened from
// dsn, outside the pool.
func PostgresListener(dsn string) Listener {
	return func(ctx context.Context, notify func(table string)) error {
		conn, err := pgx.Connect(ctx, dsn)
		if err != nil {
			return fmt.Errorf("connect: %w", err)
		}

		defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()

		if _, err := conn.Exec(ctx, "LISTEN "+channel); err != nil {
			return fmt.Errorf("listen: %w", err)
		}

		notify(Resync)

		for {
			n, err := conn.WaitForNotification(ctx)
			if err != nil {
				return err
			}

			notify(n.Payload)
		}
	}
}
