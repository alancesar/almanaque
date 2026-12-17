package competition

import (
	"context"
	"testing"

	"almanaque/internal/database"
	"almanaque/internal/testdb"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

type (
	fakeCompetitionClient struct {
		comp  football.Competition
		calls int
	}

	fakeCompetitionRepo struct {
		stored map[uint]football.Competition
	}
)

func (f *fakeCompetitionClient) GetCompetition(_ context.Context, _ uint) (football.Competition, error) {
	f.calls++
	return f.comp, nil
}

func (f *fakeCompetitionRepo) GetCompetitionByID(_ context.Context, id uint) (football.Competition, error) {
	c, ok := f.stored[id]
	if !ok {
		return football.Competition{}, apperr.ErrRecordNotFound
	}

	return c, nil
}

func (f *fakeCompetitionRepo) SaveCompetition(_ context.Context, c football.Competition) error {
	if f.stored == nil {
		f.stored = make(map[uint]football.Competition)
	}

	f.stored[c.CompetitionID] = c

	return nil
}

func TestFetchCompetition_ChecksRepositoryBeforeFIFA(t *testing.T) {
	t.Parallel()

	c := &fakeCompetitionClient{comp: football.Competition{CompetitionID: 17, Name: "FIFA World Cup"}}
	r := &fakeCompetitionRepo{stored: map[uint]football.Competition{17: {CompetitionID: 17}}}

	if err := NewFetchCompetition(c, r).Execute(t.Context(), 17); err != nil {
		t.Fatal(err)
	}

	if c.calls != 0 {
		t.Errorf("GetCompetition calls = %d, want 0 when already stored", c.calls)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestListCompetitions_Execute(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	const (
		homeID uint = 1
		awayID uint = 2
	)

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	ctx := context.Background()

	testdb.Exec(t, db, `INSERT INTO country (country_code, name) VALUES ('BRA', 'Brazil')`)
	testdb.Exec(t, db, `INSERT INTO confederation (confederation_code, name, country_code) VALUES ('CONMEBOL', 'CONMEBOL', 'BRA')`)
	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name) VALUES (0, 'Test Stadium')`)
	testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES ($1, 'BRA', 'CONMEBOL', 'Home')`, homeID)
	testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES ($1, 'BRA', 'CONMEBOL', 'Away')`, awayID)
	testdb.Exec(t, db, `INSERT INTO player (player_id, name) VALUES (1, 'Player')`)

	// Inserted out of name order on purpose: listing must sort by name.
	testdb.Exec(t, db, `INSERT INTO competition (competition_id, name, gender, age_type) VALUES (17, 'FIFA World Cup', 'Male', 'Main')`)
	testdb.Exec(t, db, `INSERT INTO competition (competition_id, name, gender, age_type) VALUES (103, 'Copa America', 'Male', 'Main')`)
	testdb.Exec(t, db, `INSERT INTO competition (competition_id, name, gender, age_type) VALUES (300, 'Empty Cup', 'Female', 'Under20')`)

	testdb.Exec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES (255711, 17, 'Qatar 2022')`)
	testdb.Exec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES (285023, 17, '2026')`)
	testdb.Exec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES (1, 103, 'Copa 2024')`)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name) VALUES (10, 255711, 17, 'Final')`)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name) VALUES (11, 1, 103, 'Final')`)

	for _, key := range []football.MatchKey{
		{MatchID: 100, CompetitionID: 17, SeasonID: 255711, StageID: 10},
		{MatchID: 101, CompetitionID: 17, SeasonID: 255711, StageID: 10},
		{MatchID: 200, CompetitionID: 103, SeasonID: 1, StageID: 11},
	} {
		match := football.Match{
			MatchKey: key,
			HomeTeam: football.MatchTeam{TeamID: homeID},
			AwayTeam: football.MatchTeam{TeamID: awayID},
		}
		if err := repository.SaveMatch(ctx, match); err != nil {
			t.Fatal(err)
		}
	}

	// World Cup: two goals in play and a shootout kick, of which only the
	// first two are on the scoreboard.
	insertGoal(t, db, 100, 17, 255711, 10, 0, football.FirstHalf)
	insertGoal(t, db, 100, 17, 255711, 10, 1, football.SecondHalf)
	insertGoal(t, db, 101, 17, 255711, 10, 0, football.PenaltyShootout)
	insertGoal(t, db, 200, 103, 1, 11, 0, football.FirstHalf)

	got, err := NewListCompetitions(repository).Execute(ctx)
	if err != nil {
		t.Fatal(err)
	}

	want := []struct {
		id                      uint
		name                    string
		seasons, matches, goals uint
	}{
		{id: 103, name: "Copa America", seasons: 1, matches: 1, goals: 1},
		{id: 300, name: "Empty Cup", seasons: 0, matches: 0, goals: 0},
		{id: 17, name: "FIFA World Cup", seasons: 2, matches: 2, goals: 2},
	}

	if len(got) != len(want) {
		t.Fatalf("competitions = %+v, want %d", got, len(want))
	}

	for i, w := range want {
		g := got[i]
		if g.CompetitionID != w.id || g.Name != w.name || g.Seasons != w.seasons || g.Matches != w.matches || g.Goals != w.goals {
			t.Errorf("competitions[%d] = %+v, want id %d %q with %d seasons, %d matches, %d goals",
				i, g, w.id, w.name, w.seasons, w.matches, w.goals)
		}
	}

	if got[1].Gender != football.Female || got[1].AgeType != football.Under20 {
		t.Errorf("competitions[1] = (Gender:%v, AgeType:%v), want (Female, Under20)", got[1].Gender, got[1].AgeType)
	}
}

func insertGoal(t *testing.T, db *sqlx.DB, matchID, competitionID, seasonID, stageID, sequence uint, period football.MatchPeriod) {
	t.Helper()

	testdb.Exec(t, db, `
		INSERT INTO match_goal (match_id, competition_id, season_id, stage_id, team_id, sequence, player_id, player_team_id, period)
		VALUES ($1, $2, $3, $4, 1, $5, 1, 1, $6)`,
		matchID, competitionID, seasonID, stageID, sequence, period.String())
}
