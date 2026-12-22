package team

import (
	"context"
	"errors"
	"slices"
	"testing"

	"almanaque/internal/database"
	"almanaque/internal/testdb"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

const (
	czechiaID uint = 43995
	russiaID  uint = 43965
)

type (
	fakeInternationalReader struct {
		teams  map[uint]football.Team
		stored []uint
	}

	fakeInternationalClient struct {
		matches []football.InternationalMatch
		err     error
		called  bool
	}
)

func (f fakeInternationalReader) GetTeamByID(_ context.Context, teamID uint) (football.Team, error) {
	team, ok := f.teams[teamID]
	if !ok {
		return football.Team{}, apperr.ErrRecordNotFound
	}

	return team, nil
}

func (f fakeInternationalReader) ListStoredMatchIDs(_ context.Context, matchIDs []uint) ([]uint, error) {
	return slices.DeleteFunc(slices.Clone(matchIDs), func(id uint) bool { return !slices.Contains(f.stored, id) }), nil
}

func (f fakeInternationalReader) ListTeamHeirs(context.Context) (football.TeamHeirs, error) {
	return football.TeamHeirs{44025: czechiaID, 44026: russiaID}, nil
}

func (f *fakeInternationalClient) GetInternationalMatches(context.Context, uint, uint) ([]football.InternationalMatch, error) {
	f.called = true

	return f.matches, f.err
}

// Czechoslovakia–Soviet Union belongs to Czechia–Russia, with neither of the
// two IDs asked for.
func TestGetInternationalHeadToHead_CountsInheritedMatches(t *testing.T) {
	t.Parallel()

	czechia := football.InternationalTeam{TeamID: czechiaID, CountryCode: "CZE"}
	russia := football.InternationalTeam{TeamID: russiaID, CountryCode: "RUS"}
	czechoslovakia := football.InternationalTeam{TeamID: 44025, CountryCode: "TCH"}
	soviets := football.InternationalTeam{TeamID: 44026, CountryCode: "URS"}

	shootout := played(russia, czechia, 1, 1)
	shootout.ResultType = football.ResultTypePenaltyShootout
	shootout.PenaltyShootout = &football.InternationalScore{Home: 5, Away: 4}
	shootout.MatchID = new(uint(10))

	abandoned := played(czechia, russia, 9, 0)
	abandoned.Status = football.MatchStatusAbandoned

	notStored := played(russia, czechia, 4, 1)
	notStored.MatchID = new(uint(11))

	client := &fakeInternationalClient{matches: []football.InternationalMatch{
		notStored, shootout, abandoned, played(czechoslovakia, soviets, 3, 0), played(soviets, czechoslovakia, 0, 2),
	}}
	uc := NewGetInternationalHeadToHead(internationalReader(), client)

	got, err := uc.Execute(context.Background(), czechiaID, russiaID, nil)
	if err != nil {
		t.Fatal(err)
	}

	if record, want := recordOf(got), [6]uint{4, 2, 1, 1, 7, 5}; record != want {
		t.Errorf("played, wins, draws, losses, goals for and against = %v, want %v", record, want)
	}

	if len(got.Matches) != 4 || got.Matches[0].MatchID != nil || got.Matches[1].MatchID == nil {
		t.Errorf("matches = %+v, want 4 with an ID only on the stored one", got.Matches)
	}

	limited, err := uc.Execute(context.Background(), russiaID, czechiaID, new(uint(1)))
	if err != nil {
		t.Fatal(err)
	}

	if record, want := recordOf(limited), [6]uint{4, 1, 1, 2, 5, 7}; len(limited.Matches) != 1 || record != want {
		t.Errorf("limited = %d matches and %v, want 1 and the whole record from the other side, %v", len(limited.Matches), record, want)
	}
}

func TestGetInternationalHeadToHead_Errors(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		teamA, teamB uint
		limit        *uint
		clientErr    error
		want         error
		called       bool
	}{
		"same team":         {teamA: czechiaID, teamB: czechiaID, want: apperr.ErrInvalidInput},
		"zero limit":        {teamA: czechiaID, teamB: russiaID, limit: new(uint(0)), want: apperr.ErrInvalidInput},
		"different genders": {teamA: czechiaID, teamB: 99, want: apperr.ErrInvalidInput},
		"unknown team":      {teamA: czechiaID, teamB: 1, want: apperr.ErrRecordNotFound},
		"fifa down":         {teamA: czechiaID, teamB: russiaID, clientErr: errors.New("timeout"), want: apperr.ErrUnavailable, called: true},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			client := &fakeInternationalClient{err: tt.clientErr}

			_, err := NewGetInternationalHeadToHead(internationalReader(), client).Execute(context.Background(), tt.teamA, tt.teamB, tt.limit)
			if !errors.Is(err, tt.want) || client.called != tt.called {
				t.Errorf("err = %v, FIFA asked = %v, want %v and %v", err, client.called, tt.want, tt.called)
			}
		})
	}
}

func TestGetInternationalHeadToHead_NoMatchesIsAnEmptyList(t *testing.T) {
	t.Parallel()

	got, err := NewGetInternationalHeadToHead(internationalReader(), &fakeInternationalClient{}).Execute(context.Background(), czechiaID, russiaID, nil)
	if err != nil || got.Matches == nil || got.MatchesPlayed != 0 {
		t.Errorf("got (%+v, %v), want an empty, non-nil list", got, err)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestListStoredMatchIDs(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	testdb.SeedWorldCup(t, repository)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name, start_date, end_date, type, "order")
		VALUES (1, 255711, 17, 'Final', '2022-12-18', '2022-12-18', 'Knockout', 6)`)
	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name) VALUES (0, 'Unknown')`)
	testdb.SaveReadModelMatch(t, repository, 25, 1, 0, 1)

	got, err := repository.ListStoredMatchIDs(context.Background(), []uint{25, 26})
	if err != nil || !slices.Equal(got, []uint{25}) {
		t.Errorf("stored = %v, %v, want [25]", got, err)
	}
}

func internationalReader() fakeInternationalReader {
	return fakeInternationalReader{
		teams: map[uint]football.Team{
			czechiaID: {TeamID: czechiaID, CountryCode: "CZE", Gender: football.Male},
			russiaID:  {TeamID: russiaID, CountryCode: "RUS", Gender: football.Male},
			99:        {TeamID: 99, CountryCode: "BRA", Gender: football.Female},
		},
		stored: []uint{10},
	}
}

func played(home, away football.InternationalTeam, homeGoals, awayGoals uint) football.InternationalMatch {
	return football.InternationalMatch{HomeTeam: home, AwayTeam: away, Score: football.InternationalScore{Home: homeGoals, Away: awayGoals}}
}

// recordOf returns matches played, team A's wins, draws, team B's wins and the
// goals of each.
func recordOf(h football.InternationalHeadToHead) [6]uint {
	return [6]uint{h.MatchesPlayed, h.TeamA.Wins, h.Draws, h.TeamB.Wins, h.TeamA.Goals, h.TeamB.Goals}
}
