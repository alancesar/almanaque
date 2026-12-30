package testdb

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"almanaque/internal/database"

	"github.com/jmoiron/sqlx"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the pgx driver for sqlx
)

const (
	// TestDSN connects to the dedicated fifa_test database on the local
	// Postgres instance provisioned by compose.yml.
	TestDSN = "host=localhost user=fifa password=fifa dbname=fifa_test port=5432 sslmode=disable"

	adminDSN = "host=localhost user=fifa password=fifa dbname=fifa port=5432 sslmode=disable"

	// advisoryLockID serializes access to the shared fifa_test database across
	// packages when `go test ./...` runs package binaries concurrently.
	advisoryLockID int64 = 0x616c6d616e617175
)

var (
	lockMu     sync.Mutex
	lockCond   = sync.NewCond(&lockMu)
	lockHolder string
	lockDepth  int
	lockDB     *sql.DB
	lockConn   *sql.Conn
)

// Open connects to the dedicated fifa_test database, creating it and applying
// backend/migrations/*.sql on first use, then truncating every runtime table so
// each test starts from a clean slate regardless of what a previous run left
// behind. That includes the seed of player_metadata: FIFA's IDs start at 1, so
// the curated names would rename the fixtures. A Postgres session advisory lock serializes concurrent test packages.
// Requires `docker compose up postgres` running.
func Open(t *testing.T) *sqlx.DB {
	t.Helper()

	acquireLock(t)

	db, err := sqlx.Connect("pgx", TestDSN)
	if err != nil {
		admin, adminErr := sqlx.Connect("pgx", adminDSN)
		if adminErr != nil {
			t.Fatalf("connect to fifa_test failed (%v) and admin connect to fifa failed (%v) — is `docker compose up postgres` running?", err, adminErr)
		}

		if _, err := admin.ExecContext(t.Context(), "CREATE DATABASE fifa_test"); err != nil {
			_ = admin.Close()
			t.Fatalf("create fifa_test database: %v", err)
		}
		_ = admin.Close()

		db, err = sqlx.Connect("pgx", TestDSN)
		if err != nil {
			t.Fatal(err)
		}
	}

	ensureSchema(t, db)

	if _, err := db.ExecContext(t.Context(), `TRUNCATE TABLE
		match_assist, match_penalty, match_substitution, match_booking, match_goal, match_player, match,
		squad_player, team, stadium, "group", stage, season, competition, confederation, country,
		city, referee, player, player_metadata, failed_event, season_stats, season_top_scorer
		RESTART IDENTITY CASCADE`); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = db.Close()
	})

	return db
}

// NewIngestionRepository returns a repository over a clean fifa_test database,
// with the admin job runs of a previous test removed (they have no season to
// cascade from).
func NewIngestionRepository(t *testing.T) *database.Postgres {
	t.Helper()

	db := Open(t)
	Exec(t, db, "DELETE FROM admin_job_run")

	return database.NewPostgres(db)
}

// Exec executes query against db and fails the test immediately on error.
func Exec(t *testing.T, db *sqlx.DB, query string, args ...any) {
	t.Helper()

	if _, err := db.ExecContext(t.Context(), query, args...); err != nil {
		t.Fatal(err)
	}
}

// AssertCount verifies that table contains exactly want rows.
func AssertCount(t *testing.T, db *sqlx.DB, table string, want int) {
	t.Helper()

	var got int
	if err := db.Get(&got, fmt.Sprintf("SELECT COUNT(*) FROM %q", table)); err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Errorf("%s count = %d, want %d", table, got, want)
	}
}

func acquireLock(t *testing.T) {
	t.Helper()

	name := t.Name()

	lockMu.Lock()
	for lockHolder != "" && lockHolder != name && !strings.HasPrefix(name, lockHolder+"/") {
		lockCond.Wait()
	}

	if lockHolder != "" {
		lockDepth++
		lockMu.Unlock()

		t.Cleanup(releaseLock)

		return
	}

	lockHolder = name
	lockDepth = 1
	lockMu.Unlock()

	db, err := sql.Open("pgx", adminDSN)
	if err != nil {
		abortLock()
		t.Fatalf("open lock connection to fifa: %v", err)
	}

	conn, err := db.Conn(t.Context())
	if err != nil {
		_ = db.Close()
		abortLock()
		t.Fatalf("connect to fifa for advisory lock (%v) — is `docker compose up postgres` running?", err)
	}

	if _, err := conn.ExecContext(t.Context(), "SELECT pg_advisory_lock($1)", advisoryLockID); err != nil {
		_ = conn.Close()
		_ = db.Close()
		abortLock()
		t.Fatalf("acquire testdb advisory lock: %v", err)
	}

	lockMu.Lock()
	lockDB = db
	lockConn = conn
	lockMu.Unlock()

	t.Cleanup(releaseLock)
}

func releaseLock() {
	lockMu.Lock()
	lockDepth--
	if lockDepth > 0 {
		lockMu.Unlock()
		return
	}

	conn := lockConn
	db := lockDB
	lockConn = nil
	lockDB = nil
	lockMu.Unlock()

	if conn != nil {
		_, _ = conn.ExecContext(context.Background(), "SELECT pg_advisory_unlock($1)", advisoryLockID)
		_ = conn.Close()
	}

	if db != nil {
		_ = db.Close()
	}

	lockMu.Lock()
	lockHolder = ""
	lockCond.Broadcast()
	lockMu.Unlock()
}

func abortLock() {
	lockMu.Lock()
	lockHolder = ""
	lockDepth = 0
	lockCond.Broadcast()
	lockMu.Unlock()
}

// ensureSchema applies the SQL init scripts in backend/migrations/ to
// fifa_test when its tables are not yet present. Postgres's
// docker-entrypoint-initdb.d only initializes the default fifa database. A
// fifa_test created by an older schema has to be dropped to pick up a change.
func ensureSchema(t *testing.T, db *sqlx.DB) {
	t.Helper()

	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve testdb file path")
	}

	migrationsDir := os.DirFS(filepath.Join(filepath.Dir(thisFile), "..", "..", "migrations"))

	var reg *string
	if err := db.Get(&reg, "SELECT to_regclass($1)", "public.stadium"); err != nil {
		t.Fatalf("check table public.stadium: %v", err)
	}

	if reg != nil {
		return
	}

	for _, file := range []string{"01_schema.sql", "02_stadium_metadata.sql", "03_player_metadata.sql"} {
		body, err := fs.ReadFile(migrationsDir, file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}

		if _, err := db.ExecContext(t.Context(), string(body)); err != nil {
			t.Fatalf("exec %s: %v", file, err)
		}
	}
}
