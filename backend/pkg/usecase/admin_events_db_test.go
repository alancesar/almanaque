package usecase

import (
	"context"
	"testing"
	"time"

	"fifa-dataset/internal/adminevents"
)

// The job_events block of migrations/01_schema.sql announces every change to the
// tables the worker writes its progress to; the admin's event stream relies on it.
//
//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestAdminEvents_TriggersAnnounceJobTableChanges(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := newBackfillDB(t)

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	tables := make(chan string, 16)

	go func() {
		_ = adminevents.PostgresListener(testDSN)(ctx, func(table string) { tables <- table })
	}()

	expect := func(want string) {
		t.Helper()

		for {
			select {
			case got := <-tables:
				if got == want {
					return
				}
			case <-ctx.Done():
				t.Fatalf("no %q notification arrived", want)
			}
		}
	}

	expect(adminevents.Resync)

	if _, err := db.ExecContext(ctx, `INSERT INTO admin_job_run (job_type, status) VALUES ('team_rankings', 'succeeded')`); err != nil {
		t.Fatal(err)
	}
	expect("admin_job_run")

	if _, err := db.ExecContext(ctx, `UPDATE admin_job_run SET error = ''`); err != nil {
		t.Fatal(err)
	}
	expect("admin_job_run")
}
