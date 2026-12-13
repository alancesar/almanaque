package usecase

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"fifa-dataset/internal/database"
	"fifa-dataset/internal/fifa"
	"fifa-dataset/pkg/football"

	"github.com/jmoiron/sqlx"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	fifaWorldCupCompetitionID = 17

	cityFixtureID = "400256355"
	teamFixtureID = "1884426"

	testDSN      = "host=localhost user=fifa password=fifa dbname=fifa_test port=5432 sslmode=disable"
	testAdminDSN = "host=localhost user=fifa password=fifa dbname=fifa port=5432 sslmode=disable"
)

var (
	//go:embed testdata/*.json
	fixtures embed.FS
)

type (
	fakeLogger struct{}

	// fakeSeasonEventPublisher captures the SEASON_SAVED payloads the backfill
	// emits, so the test can drive the downstream chain with them.
	fakeSeasonEventPublisher struct {
		published []football.Season
	}

	// fakeChainEventPublisher no-ops the season-chain events: the test invokes
	// each stage explicitly instead of routing events through a broker.
	fakeChainEventPublisher struct{}
)

func (fakeLogger) Info(string, map[string]any) {}

func (f *fakeSeasonEventPublisher) PublishSeasonSaved(_ context.Context, season football.Season) error {
	f.published = append(f.published, season)
	return nil
}

func (fakeChainEventPublisher) PublishStagesFetched(context.Context, football.Season) error {
	return nil
}
func (fakeChainEventPublisher) PublishGroupsFetched(context.Context, football.Season) error {
	return nil
}
func (fakeChainEventPublisher) PublishStadiumsFetched(context.Context, football.Season) error {
	return nil
}
func (fakeChainEventPublisher) PublishSquadsFetched(context.Context, football.Season) error {
	return nil
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestBackfill_Execute(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	srv := newBackfillStub(t)
	db := newBackfillDB(t)

	client := fifa.NewClient(srv.URL)
	repository := database.NewPostgres(db)
	seasonPublisher := &fakeSeasonEventPublisher{}
	backfill := NewBackfill(client, repository, seasonPublisher, fakeLogger{})

	if err := backfill.Execute(context.Background(), fifaWorldCupCompetitionID); err != nil {
		t.Fatal(err)
	}

	if len(seasonPublisher.published) != 1 || seasonPublisher.published[0].SeasonID != 285023 {
		t.Fatalf("published seasons = %+v, want one with SeasonID 285023", seasonPublisher.published)
	}

	runSeasonChain(t, client, repository, seasonPublisher.published)
	assertBackfillRows(t, db)
}

func TestBackfill_wants(t *testing.T) {
	t.Parallel()

	past := football.SeasonStats{StartDate: time.Now().Add(-24 * time.Hour)}
	future := football.SeasonStats{StartDate: time.Now().Add(24 * time.Hour)}

	for name, tc := range map[string]struct {
		uc           Backfill
		past, future bool
	}{
		"default skips upcoming seasons":      {Backfill{}, true, false},
		"WithUpcoming loads upcoming seasons": {Backfill{includeUpcoming: true}, true, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := tc.uc.wants(past); got != tc.past {
				t.Errorf("wants(past) = %v, want %v", got, tc.past)
			}

			if got := tc.uc.wants(future); got != tc.future {
				t.Errorf("wants(future) = %v, want %v", got, tc.future)
			}
		})
	}
}

// newBackfillStub serves the fixture matching each request's path. city.json
// and team.json are single fixed-ID fixtures, so their cases also set
// placeholder: without substituting the request's trailing path segment for
// it, every distinct city/team ID requested during backfill would decode to
// the same row and collapse via upsert, making the resulting counts
// meaningless.
func newBackfillStub(t *testing.T) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var fixture, placeholder string

		switch {
		case r.URL.Path == "/countries":
			fixture = "countries.json"
		case r.URL.Path == "/confederations":
			fixture = "confederations.json"
		case r.URL.Path == "/competitions/17":
			fixture = "competition.json"
		case r.URL.Path == "/competitionstatistics/competition/17":
			fixture = "stats.json"
		case r.URL.Path == "/seasons/285023":
			fixture = "season.json"
		case r.URL.Path == "/stages":
			fixture = "stages.json"
		case r.URL.Path == "/competitiongroups":
			fixture = "groups.json"
		case r.URL.Path == "/stadiums/season/285023":
			fixture = "stadiums.json"
		case r.URL.Path == "/teams/squads/all/17/285023":
			fixture = "squads.json"
		case r.URL.Path == "/calendar/matches":
			fixture = "matches.json"
		case strings.HasPrefix(r.URL.Path, "/cities/id/"):
			fixture, placeholder = "city.json", cityFixtureID
		case strings.HasPrefix(r.URL.Path, "/teams/"):
			fixture, placeholder = "team.json", teamFixtureID
		default:
			t.Errorf("unexpected request: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}

		body, err := fixtures.ReadFile("testdata/" + fixture)
		if err != nil {
			t.Errorf("read fixture: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if placeholder != "" {
			id := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
			body = bytes.ReplaceAll(body, []byte(placeholder), []byte(id))
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body) //nolint:gosec // G705: body is a static fixture from testdata, not user input
	}))
	t.Cleanup(srv.Close)

	return srv
}

// newBackfillDB connects to a dedicated fifa_test database on the same local
// Postgres instance compose.yml provisions, creating it and applying
// backend/migrations/*.sql on first use, then truncating every runtime table so
// each test starts from a clean slate regardless of what a previous run left
// behind. Requires `docker compose up postgres` running.
func newBackfillDB(t *testing.T) *sqlx.DB {
	t.Helper()

	db, err := sqlx.Connect("pgx", testDSN)
	if err != nil {
		admin, adminErr := sqlx.Connect("pgx", testAdminDSN)
		if adminErr != nil {
			t.Fatalf("connect to fifa_test failed (%v) and admin connect to fifa failed (%v) — is `docker compose up postgres` running?", err, adminErr)
		}

		if _, err := admin.Exec("CREATE DATABASE fifa_test"); err != nil {
			_ = admin.Close()
			t.Fatalf("create fifa_test database: %v", err)
		}
		_ = admin.Close()

		db, err = sqlx.Connect("pgx", testDSN)
		if err != nil {
			t.Fatal(err)
		}
	}

	ensureTestSchema(t, db)

	if _, err := db.Exec(`TRUNCATE TABLE
		match_assist, match_penalty, match_substitution, match_booking, match_goal, match_player, match,
		squad_player, team, stadium, "group", stage, season, competition, confederation, country,
		city, referee, player, failed_event, season_stats, season_top_scorer
		RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = db.Close()
	})

	return db
}

// ensureTestSchema applies the SQL init scripts in backend/migrations/ to
// fifa_test when its tables are not yet present. Postgres's
// docker-entrypoint-initdb.d only initializes the default fifa database.
func ensureTestSchema(t *testing.T, db *sqlx.DB) {
	t.Helper()

	migrationsDir := os.DirFS("../../migrations")
	scripts := []struct {
		table string
		file  string
	}{
		{"public.stadium", "01_schema.sql"},
		{"public.stadium_metadata", "02_stadium_metadata.sql"},
	}

	for _, s := range scripts {
		var reg *string
		if err := db.Get(&reg, "SELECT to_regclass($1)", s.table); err != nil {
			t.Fatalf("check table %s: %v", s.table, err)
		}
		if reg != nil {
			continue
		}

		body, err := fs.ReadFile(migrationsDir, s.file)
		if err != nil {
			t.Fatalf("read %s: %v", s.file, err)
		}

		if _, err := db.Exec(string(body)); err != nil {
			t.Fatalf("exec %s: %v", s.file, err)
		}
	}

	// A fifa_test created before the admin job history existed: apply the
	// idempotent block the schema marks.
	body, err := fs.ReadFile(migrationsDir, "01_schema.sql")
	if err != nil {
		t.Fatalf("read 01_schema.sql: %v", err)
	}

	script := string(body)
	if start, end := strings.Index(script, "-- admin_job_run:start"), strings.Index(script, "-- admin_job_run:end"); start >= 0 && end > start {
		if _, err := db.ExecContext(context.Background(), script[start:end]); err != nil {
			t.Fatalf("apply admin_job_run: %v", err)
		}
	}

	// A fifa_test created before the source column existed keeps its old
	// tables: add the column the way the schema comments describe.
	for _, table := range []string{"season_stats", "season_top_scorer"} {
		if _, err := db.Exec(`ALTER TABLE ` + table + ` ADD COLUMN IF NOT EXISTS source text NOT NULL
			DEFAULT 'fifa' CHECK (source IN ('fifa', 'derived'))`); err != nil {
			t.Fatalf("add %s.source: %v", table, err)
		}
	}
}

func mustExec(t *testing.T, db *sqlx.DB, query string, args ...any) {
	t.Helper()

	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func assertCount(t *testing.T, db *sqlx.DB, table string, want int) {
	t.Helper()

	var got int
	if err := db.Get(&got, fmt.Sprintf("SELECT COUNT(*) FROM %q", table)); err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Errorf("%s count = %d, want %d", table, got, want)
	}
}

// runSeasonChain executes, for each published season, the stages that follow
// SEASON_SAVED in the order the event chain enforces.
func runSeasonChain(t *testing.T, client *fifa.Client, repository *database.Postgres, seasons []football.Season) {
	t.Helper()

	ctx := context.Background()
	chain := fakeChainEventPublisher{}
	for _, season := range seasons {
		if err := NewFetchStages(client, repository, chain).Execute(ctx, season); err != nil {
			t.Fatal(err)
		}
		if err := NewFetchGroups(client, repository, chain).Execute(ctx, season); err != nil {
			t.Fatal(err)
		}
		if err := NewFetchStadiums(client, repository, chain).Execute(ctx, season); err != nil {
			t.Fatal(err)
		}
		if err := NewFetchSquads(client, repository, chain).Execute(ctx, season); err != nil {
			t.Fatal(err)
		}
		if err := NewFetchMatches(client, repository, &fakeMatchEventPublisher{}).Execute(ctx, season); err != nil {
			t.Fatal(err)
		}
	}
}

// assertBackfillRows checks the rows the whole chain left in the database.
func assertBackfillRows(t *testing.T, db *sqlx.DB) {
	t.Helper()

	assertCount(t, db, "country", 7)
	assertCount(t, db, "confederation", 6)
	assertCount(t, db, "competition", 1)
	assertCount(t, db, "season", 1)
	assertCount(t, db, "stage", 7)
	assertCount(t, db, "group", 10)
	assertCount(t, db, "city", 10)
	assertCount(t, db, "stadium", 10)
	assertCount(t, db, "team", 3)
	assertCount(t, db, "player", 30)
	assertCount(t, db, "squad_player", 30)
	assertCount(t, db, "match", 10)

	var competitionName, competitionAgeType string
	if err := db.QueryRow("SELECT name, age_type FROM competition WHERE competition_id = $1", fifaWorldCupCompetitionID).
		Scan(&competitionName, &competitionAgeType); err != nil {
		t.Fatal(err)
	}
	if competitionName != "FIFA World Cup™" || competitionAgeType != "Main" {
		t.Errorf("competition = (%q, %q), want (%q, %q)", competitionName, competitionAgeType, "FIFA World Cup™", "Main")
	}

	var teamAgeType string
	if err := db.Get(&teamAgeType, "SELECT age_type FROM team ORDER BY team_id LIMIT 1"); err != nil {
		t.Fatal(err)
	}
	if teamAgeType != "Main" {
		t.Errorf("team.AgeType = %q, want %q", teamAgeType, "Main")
	}

	var seasonID, homeTeamID, awayTeamID uint
	if err := db.QueryRow("SELECT season_id, home_team_id, away_team_id FROM match ORDER BY match_id LIMIT 1").
		Scan(&seasonID, &homeTeamID, &awayTeamID); err != nil {
		t.Fatal(err)
	}
	if seasonID != 285023 {
		t.Errorf("match.SeasonID = %d, want 285023", seasonID)
	}
	if homeTeamID == 0 || awayTeamID == 0 {
		t.Errorf("match has zero-value team IDs: home=%d away=%d", homeTeamID, awayTeamID)
	}
}
