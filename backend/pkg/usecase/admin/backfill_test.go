package admin_test

import (
	"bytes"
	"context"
	"embed"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"almanaque/internal/database"
	"almanaque/internal/fifa"
	"almanaque/internal/testdb"
	"almanaque/pkg/football"
	"almanaque/pkg/usecase/admin"
	"almanaque/pkg/usecase/match"
	"almanaque/pkg/usecase/season"
	"almanaque/pkg/usecase/stadium"
	"almanaque/pkg/usecase/team"

	"github.com/jmoiron/sqlx"
)

const (
	fifaWorldCupCompetitionID = 17

	cityFixtureID = "400256355"
	teamFixtureID = "1884426"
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

func (fakeLogger) Info(context.Context, string, map[string]any) {}

func (f *fakeSeasonEventPublisher) PublishSeasonSaved(_ context.Context, s football.Season) error {
	f.published = append(f.published, s)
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
func (fakeChainEventPublisher) PublishMatchSaved(context.Context, football.Match) error {
	return nil
}
func (fakeChainEventPublisher) PublishMatchesFetched(context.Context, football.Season) error {
	return nil
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestBackfill_Execute(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	srv := newBackfillStub(t)
	db := testdb.Open(t)

	client := fifa.NewClient(srv.URL, nil)
	repository := database.NewPostgres(db)
	seasonPublisher := &fakeSeasonEventPublisher{}
	backfill := admin.NewBackfill(client, repository, seasonPublisher, fakeLogger{})

	if err := backfill.Execute(context.Background(), fifaWorldCupCompetitionID); err != nil {
		t.Fatal(err)
	}

	if len(seasonPublisher.published) != 1 || seasonPublisher.published[0].SeasonID != 285023 {
		t.Fatalf("published seasons = %+v, want one with SeasonID 285023", seasonPublisher.published)
	}

	runSeasonChain(t, client, repository, seasonPublisher.published)
	assertBackfillRows(t, db)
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

// runSeasonChain executes, for each published season, the stages that follow
// SEASON_SAVED in the order the event chain enforces.
func runSeasonChain(t *testing.T, client *fifa.Client, repository *database.Postgres, seasons []football.Season) {
	t.Helper()

	ctx := context.Background()
	chain := fakeChainEventPublisher{}
	for _, s := range seasons {
		if err := season.NewFetchStages(client, repository, chain).Execute(ctx, s); err != nil {
			t.Fatal(err)
		}
		if err := season.NewFetchGroups(client, repository, chain).Execute(ctx, s); err != nil {
			t.Fatal(err)
		}
		if err := stadium.NewFetchStadiums(client, repository, chain).Execute(ctx, s); err != nil {
			t.Fatal(err)
		}
		if err := team.NewFetchSquads(client, repository, chain).Execute(ctx, s); err != nil {
			t.Fatal(err)
		}
		if err := match.NewFetchMatches(client, repository, chain).Execute(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
}

// assertBackfillRows checks the rows the whole chain left in the database.
func assertBackfillRows(t *testing.T, db *sqlx.DB) {
	t.Helper()

	testdb.AssertCount(t, db, "country", 7)
	testdb.AssertCount(t, db, "confederation", 6)
	testdb.AssertCount(t, db, "competition", 1)
	testdb.AssertCount(t, db, "season", 1)
	testdb.AssertCount(t, db, "stage", 7)
	testdb.AssertCount(t, db, "group", 10)
	testdb.AssertCount(t, db, "city", 10)
	testdb.AssertCount(t, db, "stadium", 10)
	testdb.AssertCount(t, db, "team", 3)
	testdb.AssertCount(t, db, "player", 30)
	testdb.AssertCount(t, db, "squad_player", 30)
	testdb.AssertCount(t, db, "match", 10)

	var competitionName, competitionAgeType string
	if err := db.QueryRowContext(t.Context(), "SELECT name, age_type FROM competition WHERE competition_id = $1", fifaWorldCupCompetitionID).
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
	if err := db.QueryRowContext(t.Context(), "SELECT season_id, home_team_id, away_team_id FROM match ORDER BY match_id LIMIT 1").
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
