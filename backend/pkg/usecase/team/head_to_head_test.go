package team

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

type (
	fakeHeadToHeadReader struct {
		teams        map[uint]football.Team
		competitions map[uint]football.Competition
		matches      []football.HeadToHeadMatch
		topScorers   []football.HeadToHeadTopScorer

		gotGender        football.Gender
		gotAgeType       football.AgeType
		gotCompetitionID *uint
		gotScorerMatchID []uint
	}
)

func (f *fakeHeadToHeadReader) GetTeamByID(_ context.Context, teamID uint) (football.Team, error) {
	team, ok := f.teams[teamID]
	if !ok {
		return football.Team{}, apperr.ErrRecordNotFound
	}

	return team, nil
}

func (f *fakeHeadToHeadReader) GetCompetitionByID(_ context.Context, competitionID uint) (football.Competition, error) {
	comp, ok := f.competitions[competitionID]
	if !ok {
		return football.Competition{}, apperr.ErrRecordNotFound
	}

	return comp, nil
}

func (f *fakeHeadToHeadReader) ListHeadToHeadMatches(
	_ context.Context,
	_, _ uint,
	competitionID *uint,
	gender football.Gender,
	ageType football.AgeType,
) ([]football.HeadToHeadMatch, error) {
	f.gotCompetitionID = competitionID
	f.gotGender = gender
	f.gotAgeType = ageType

	return f.matches, nil
}

func (f *fakeHeadToHeadReader) ListHeadToHeadTopScorers(_ context.Context, _, _ uint, matchIDs []uint, _ uint) ([]football.HeadToHeadTopScorer, error) {
	f.gotScorerMatchID = matchIDs

	return f.topScorers, nil
}

func (f *fakeHeadToHeadReader) ListTeamHeirs(context.Context) (football.TeamHeirs, error) {
	return football.TeamHeirs{44023: 43948, 43975: 1902465}, nil
}

func TestGetHeadToHead_Execute_Aggregates(t *testing.T) {
	t.Parallel()

	const (
		argID uint = 43922
		fraID uint = 43946
	)

	reader := &fakeHeadToHeadReader{
		teams: map[uint]football.Team{
			argID: {TeamID: argID, Name: "Argentina", CountryCode: "ARG", Gender: football.Male, AgeType: football.Main},
			fraID: {TeamID: fraID, Name: "France", CountryCode: "FRA", Gender: football.Male, AgeType: football.Main},
		},
		competitions: map[uint]football.Competition{
			17: {CompetitionID: 17, Name: "FIFA World Cup", Gender: football.Male, AgeType: football.Main},
		},
		// Ordered newest first, mirroring Postgres.
		matches: []football.HeadToHeadMatch{
			{
				Match: football.Match{
					MatchKey:             football.MatchKey{MatchID: 400, CompetitionID: 17, SeasonID: 255711},
					Date:                 time.Date(2022, 12, 18, 15, 0, 0, 0, time.UTC),
					HomeTeam:             football.MatchTeam{TeamID: argID},
					AwayTeam:             football.MatchTeam{TeamID: fraID},
					RegularScore:         football.Score{Home: 3, Away: 3},
					PenaltyShootoutScore: &football.Score{Home: 4, Away: 2},
					WinnerID:             new(argID),
					MatchStatus:          football.MatchStatusPlayed,
					ResultType:           football.ResultTypePenaltyShootout,
				},
				CompetitionName: "FIFA World Cup",
				SeasonName:      "Qatar 2022",
				StageName:       "Final",
				HomeTeamName:    "Argentina",
				AwayTeamName:    "France",
			},
			{
				Match: football.Match{
					MatchKey:     football.MatchKey{MatchID: 300, CompetitionID: 17, SeasonID: 254645},
					Date:         time.Date(2018, 6, 30, 14, 0, 0, 0, time.UTC),
					HomeTeam:     football.MatchTeam{TeamID: fraID},
					AwayTeam:     football.MatchTeam{TeamID: argID},
					RegularScore: football.Score{Home: 4, Away: 3},
					WinnerID:     new(fraID),
					MatchStatus:  football.MatchStatusPlayed,
					ResultType:   football.ResultTypeNormalResult,
				},
				CompetitionName: "FIFA World Cup",
				SeasonName:      "Russia 2018",
				StageName:       "Round of 16",
				HomeTeamName:    "France",
				AwayTeamName:    "Argentina",
			},
			{
				Match: football.Match{
					MatchKey:     football.MatchKey{MatchID: 200, CompetitionID: 17, SeasonID: 50},
					Date:         time.Date(1978, 6, 6, 22, 15, 0, 0, time.UTC),
					HomeTeam:     football.MatchTeam{TeamID: argID},
					AwayTeam:     football.MatchTeam{TeamID: fraID},
					RegularScore: football.Score{Home: 2, Away: 1},
					WinnerID:     new(argID),
					MatchStatus:  football.MatchStatusPlayed,
					ResultType:   football.ResultTypeNormalResult,
				},
				CompetitionName: "FIFA World Cup",
				SeasonName:      "Argentina 1978",
				StageName:       "First Stage",
				HomeTeamName:    "Argentina",
				AwayTeamName:    "France",
			},
			{
				Match: football.Match{
					MatchKey:     football.MatchKey{MatchID: 100, CompetitionID: 17, SeasonID: 1},
					Date:         time.Date(1930, 7, 15, 19, 0, 0, 0, time.UTC),
					HomeTeam:     football.MatchTeam{TeamID: argID},
					AwayTeam:     football.MatchTeam{TeamID: fraID},
					RegularScore: football.Score{Home: 1, Away: 0},
					WinnerID:     new(argID),
					MatchStatus:  football.MatchStatusPlayed,
					ResultType:   football.ResultTypeNormalResult,
				},
				CompetitionName: "FIFA World Cup",
				SeasonName:      "Uruguay 1930",
				StageName:       "Group 1",
				HomeTeamName:    "Argentina",
				AwayTeamName:    "France",
			},
		},
		topScorers: []football.HeadToHeadTopScorer{
			{Player: football.Player{PlayerID: 7, Name: "Kylian MBAPPE"}, TeamID: fraID, Goals: 5},
			{Player: football.Player{PlayerID: 10, Name: "Lionel MESSI"}, TeamID: argID, Goals: 2},
		},
	}

	got, err := NewGetHeadToHead(reader).Execute(t.Context(), football.HeadToHeadFilter{
		TeamAID:     argID,
		TeamBID:     fraID,
		RecentLimit: new(uint(2)),
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if reader.gotGender != football.Male {
		t.Errorf("queried gender = %v, want Male", reader.gotGender)
	}

	if reader.gotAgeType != football.Main {
		t.Errorf("queried age type = %v, want Main", reader.gotAgeType)
	}

	assertHeadToHeadSummary(t, got)
	assertHeadToHeadSides(t, got)
	assertHeadToHeadHighlights(t, got)
}

func TestGetHeadToHead_Execute_NoMatches(t *testing.T) {
	t.Parallel()

	reader := &fakeHeadToHeadReader{
		teams: map[uint]football.Team{
			1: {TeamID: 1, Name: "Brazil", Gender: football.Male},
			2: {TeamID: 2, Name: "Iceland", Gender: football.Male},
		},
	}

	got, err := NewGetHeadToHead(reader).Execute(t.Context(), football.HeadToHeadFilter{TeamAID: 1, TeamBID: 2})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if got.MatchesPlayed != 0 || got.BiggestWin != nil || got.FirstMatch != nil || got.LastMatch != nil {
		t.Errorf("empty h2h = %+v, want zeros and nil pointers", got)
	}

	if got.RecentMatches == nil || got.Competitions == nil || got.TopScorers == nil || got.TeamA.Form == nil || got.TeamB.Form == nil {
		t.Errorf("empty h2h slices must be non-nil for JSON [] serialization: %+v", got)
	}
}

func TestGetHeadToHead_Execute_ValidationErrors(t *testing.T) {
	t.Parallel()

	reader := &fakeHeadToHeadReader{
		teams: map[uint]football.Team{
			43924:   {TeamID: 43924, Name: "Brazil", Gender: football.Male, AgeType: football.Main},
			43922:   {TeamID: 43922, Name: "Argentina", Gender: football.Male, AgeType: football.Main},
			1882881: {TeamID: 1882881, Name: "Brazil", Gender: football.Female, AgeType: football.Main},
			1888242: {TeamID: 1888242, Name: "Argentina", Gender: football.Male, AgeType: football.Under20},
			1889265: {TeamID: 1889265, Name: "Argentina", Gender: football.Male, AgeType: football.Olympic},
		},
		competitions: map[uint]football.Competition{
			103: {CompetitionID: 103, Name: "FIFA Women's World Cup", Gender: football.Female, AgeType: football.Main},
			104: {CompetitionID: 104, Name: "FIFA U-20 World Cup", Gender: football.Male, AgeType: football.Under20},
		},
	}

	tests := []struct {
		name    string
		filter  football.HeadToHeadFilter
		wantErr error
	}{
		{"same team", football.HeadToHeadFilter{TeamAID: 43924, TeamBID: 43924}, apperr.ErrInvalidInput},
		{"zero limit", football.HeadToHeadFilter{TeamAID: 43924, TeamBID: 43922, RecentLimit: new(uint(0))}, apperr.ErrInvalidInput},
		{"excessive limit", football.HeadToHeadFilter{TeamAID: 43924, TeamBID: 43922, RecentLimit: new(uint(51))}, apperr.ErrInvalidInput},
		{"different genders", football.HeadToHeadFilter{TeamAID: 43924, TeamBID: 1882881}, apperr.ErrInvalidInput},
		{"different age types senior vs u20", football.HeadToHeadFilter{TeamAID: 43924, TeamBID: 1888242}, apperr.ErrInvalidInput},
		{"different age types senior vs olympic", football.HeadToHeadFilter{TeamAID: 43924, TeamBID: 1889265}, apperr.ErrInvalidInput},
		{"competition gender mismatch", football.HeadToHeadFilter{TeamAID: 43924, TeamBID: 43922, CompetitionID: new(uint(103))}, apperr.ErrInvalidInput},
		{"competition age type mismatch", football.HeadToHeadFilter{TeamAID: 43924, TeamBID: 43922, CompetitionID: new(uint(104))}, apperr.ErrInvalidInput},
		{"unknown team A", football.HeadToHeadFilter{TeamAID: 999, TeamBID: 43922}, apperr.ErrRecordNotFound},
		{"unknown team B", football.HeadToHeadFilter{TeamAID: 43924, TeamBID: 999}, apperr.ErrRecordNotFound},
		{"unknown competition", football.HeadToHeadFilter{TeamAID: 43924, TeamBID: 43922, CompetitionID: new(uint(999))}, apperr.ErrRecordNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if _, err := NewGetHeadToHead(reader).Execute(t.Context(), tt.filter); !errors.Is(err, tt.wantErr) {
				t.Errorf("Execute(%+v) error = %v, want %v", tt.filter, err, tt.wantErr)
			}
		})
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestGetHeadToHead_Execute_Postgres(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	ctx := context.Background()

	seedHeadToHeadFixture(t, db, repository)

	uc := NewGetHeadToHead(repository)

	got, err := uc.Execute(ctx, football.HeadToHeadFilter{TeamAID: 1, TeamBID: 2})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	// Fixture has 2 played matches (one shootout draw + one 4-1 away win for team 1)
	// and 1 scheduled ToBePlayed match that must be excluded.
	if got.MatchesPlayed != 2 || got.TeamA.Wins != 1 || got.TeamB.Wins != 0 || got.Draws != 1 || got.TeamA.PenaltyShootoutWins != 1 {
		t.Errorf("summary = %+v, want 2 played, 1W-1D-0L, 1 shootout win for team A", got)
	}

	if got.BiggestWin == nil || got.BiggestWin.MatchID != 10 || got.BiggestWin.CompetitionName != "FIFA World Cup" {
		t.Errorf("biggest win = %+v, want match 10 in FIFA World Cup", got.BiggestWin)
	}

	// Only regular/penalty goals count; own goals and shootout kicks are excluded.
	if len(got.TopScorers) != 1 || got.TopScorers[0].Player.PlayerID != 10 || got.TopScorers[0].Goals != 2 {
		t.Errorf("top scorers = %+v, want only player 10 with 2 goals", got.TopScorers)
	}

	assertHeadToHeadPostgresGuards(t, uc, repository)
}

// Germany v Serbia includes West Germany v Yugoslavia, with neither ID.
func TestGetHeadToHead_Execute_CountsInheritedTeams(t *testing.T) {
	t.Parallel()

	const (
		ger, frg uint = 43948, 44023
		srb, yug uint = 1902465, 43975
	)

	played := func(home, away, homeGoals, awayGoals uint) football.HeadToHeadMatch {
		return football.HeadToHeadMatch{Match: football.Match{
			HomeTeam:     football.MatchTeam{TeamID: home},
			AwayTeam:     football.MatchTeam{TeamID: away},
			RegularScore: football.Score{Home: homeGoals, Away: awayGoals},
			ResultType:   football.ResultTypeNormalResult,
		}}
	}

	shootout := played(yug, frg, 1, 1)
	shootout.ResultType = football.ResultTypePenaltyShootout
	shootout.PenaltyShootoutScore = &football.Score{Home: 2, Away: 4}

	reader := &fakeHeadToHeadReader{
		teams:   map[uint]football.Team{ger: {TeamID: ger}, srb: {TeamID: srb}},
		matches: []football.HeadToHeadMatch{played(ger, srb, 0, 1), shootout, played(yug, frg, 0, 2), played(frg, yug, 4, 1)},
	}

	got, err := NewGetHeadToHead(reader).Execute(t.Context(), football.HeadToHeadFilter{TeamAID: ger, TeamBID: srb})
	if err != nil {
		t.Fatal(err)
	}

	if a := got.TeamA; a.Wins != 2 || a.PenaltyShootoutWins != 1 || a.GoalsFor != 7 || a.GoalsAgainst != 3 {
		t.Errorf("Germany = %+v, want 2 wins, 1 shootout, 7 goals for and 3 against", a)
	}

	if b := got.TeamB; b.Wins != 1 || b.PenaltyShootoutWins != 0 || got.Draws != 1 {
		t.Errorf("Serbia = %+v with %d draws, want 1 win and 1 draw", b, got.Draws)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestGetHeadToHead_Execute_InheritedMatchesFromDatabase(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	const ger, frg, arg uint = 43948, 44023, 1

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	testdb.SeedWorldCup(t, repository)
	testdb.Exec(t, db, `INSERT INTO country (country_code, name) VALUES ('GER', 'Germany'), ('FRG', 'Germany FR')`)
	mustSaveTeam(t, repository, ger, "GER", "Germany", football.Male, football.Main)
	mustSaveTeam(t, repository, frg, "FRG", "Germany FR", football.Male, football.Main)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name, start_date, end_date, type, "order")
		VALUES (1, 255711, 17, 'Final', '2022-12-18', '2022-12-18', 'Knockout', 6)`)
	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name) VALUES (0, 'Unknown')`)
	testdb.Exec(t, db, `INSERT INTO player (player_id, name, short_name, birth_date, weight, height) VALUES (10, 'Lothar MATTHAUS', '', '1961-03-21', 0, 0)`)

	var matches []football.Match
	for id, home := range map[uint]uint{1: frg, 2: ger} {
		matches = append(matches, football.Match{
			MatchKey:     football.MatchKey{MatchID: id, CompetitionID: 17, SeasonID: 255711, StageID: 1},
			HomeTeam:     football.MatchTeam{TeamID: home},
			AwayTeam:     football.MatchTeam{TeamID: arg},
			RegularScore: football.Score{Home: 1},
			MatchStatus:  football.MatchStatusPlayed,
		})
	}

	if err := repository.SaveMatches(t.Context(), matches); err != nil {
		t.Fatal(err)
	}

	testdb.Exec(t, db, `INSERT INTO match_goal (match_id, competition_id, season_id, stage_id, team_id, sequence, player_id, player_team_id, type, minute, period) VALUES
		(1, 17, 255711, 1, 44023, 0, 10, 44023, 'Goal', '1', 'FirstHalf'),
		(2, 17, 255711, 1, 43948, 0, 10, 43948, 'Goal', '1', 'FirstHalf')`)

	uc := NewGetHeadToHead(repository)

	// The heir has both matches and one tally for the player; the inherited team
	// keeps its own.
	for teamID, want := range map[uint]uint{ger: 2, frg: 1} {
		got, err := uc.Execute(t.Context(), football.HeadToHeadFilter{TeamAID: teamID, TeamBID: arg})
		if err != nil {
			t.Fatal(err)
		}

		if got.TeamA.Wins != want || len(got.TopScorers) != 1 || got.TopScorers[0].Goals != want || got.TopScorers[0].TeamID != teamID {
			t.Errorf("team %d: %d wins, scorers %+v, want %d and one scorer with as many", teamID, got.TeamA.Wins, got.TopScorers, want)
		}

		if last := got.FirstMatch; last.HomeCountryCode == "" || last.AwayCountryCode != "ARG" {
			t.Errorf("team %d: country codes = %q and %q", teamID, last.HomeCountryCode, last.AwayCountryCode)
		}
	}
}

func assertHeadToHeadPostgresGuards(t *testing.T, uc *GetHeadToHead, repository *database.Postgres) {
	t.Helper()

	ctx := context.Background()

	// Comparing male team (1) against female team (101) fails with ErrInvalidInput.
	if _, err := uc.Execute(ctx, football.HeadToHeadFilter{TeamAID: 1, TeamBID: 101}); !errors.Is(err, apperr.ErrInvalidInput) {
		t.Errorf("male vs female error = %v, want ErrInvalidInput", err)
	}

	// Comparing senior team (1) against U-20 team (102) fails with ErrInvalidInput.
	if _, err := uc.Execute(ctx, football.HeadToHeadFilter{TeamAID: 1, TeamBID: 102}); !errors.Is(err, apperr.ErrInvalidInput) {
		t.Errorf("senior vs u20 error = %v, want ErrInvalidInput", err)
	}

	// Filtering stored teams by AgeType returns only matching category teams.
	u20 := football.Under20
	u20Teams, err := NewListStoredTeams(repository).Execute(ctx, football.TeamFilter{AgeType: &u20})
	if err != nil {
		t.Fatalf("ListStoredTeams(Under20) error = %v", err)
	}

	if len(u20Teams) != 1 || u20Teams[0].TeamID != 102 {
		t.Errorf("ListStoredTeams(Under20) = %+v, want only team 102", u20Teams)
	}
}

func seedHeadToHeadFixture(t *testing.T, db *sqlx.DB, repository *database.Postgres) {
	t.Helper()

	ctx := context.Background()

	testdb.SeedWorldCup(t, repository)
	testdb.Exec(t, db, `UPDATE team SET gender = 'Male', age_type = 'Main' WHERE team_id IN (1, 2)`)
	testdb.Exec(t, db, `UPDATE competition SET age_type = 'Main' WHERE competition_id = 17`)

	mustSaveTeam(t, repository, 101, "ARG", "Argentina Women", football.Female, football.Main)
	mustSaveTeam(t, repository, 102, "ARG", "Argentina U-20", football.Male, football.Under20)

	if err := repository.SaveCompetition(ctx, football.Competition{
		CompetitionID: 103, Name: "FIFA Women's World Cup", Gender: football.Female, AgeType: football.Main,
	}); err != nil {
		t.Fatal(err)
	}

	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name, start_date, end_date, type, "order", created_at, updated_at)
		VALUES (285077, 255711, 17, 'Final', '2022-12-18', '2022-12-18', 'Knockout', 6, now(), now())`)
	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name, city_id, created_at, updated_at)
		VALUES (1, 'Lusail Stadium', NULL, now(), now())`)
	testdb.Exec(t, db, `INSERT INTO player (player_id, name, short_name, birth_date, weight, height, created_at, updated_at) VALUES
		(10, 'Lionel MESSI', 'MESSI', '1987-06-24', 0, 0, now(), now()),
		(11, 'Own Goal Player', 'OWNGOAL', '1995-01-01', 0, 0, now(), now())`)

	matches := []football.Match{
		{
			MatchKey:     football.MatchKey{MatchID: 10, CompetitionID: 17, SeasonID: 255711, StageID: 285077},
			Date:         time.Date(2018, 6, 30, 14, 0, 0, 0, time.UTC),
			LocalDate:    time.Date(2018, 6, 30, 17, 0, 0, 0, time.UTC),
			HomeTeam:     football.MatchTeam{TeamID: 2},
			AwayTeam:     football.MatchTeam{TeamID: 1},
			RegularScore: football.Score{Home: 1, Away: 4},
			Stadium:      football.Stadium{StadiumID: 1},
			WinnerID:     new(uint(1)),
			MatchStatus:  football.MatchStatusPlayed,
			ResultType:   football.ResultTypeNormalResult,
			MatchNumber:  50,
		},
		{
			MatchKey:             football.MatchKey{MatchID: 20, CompetitionID: 17, SeasonID: 255711, StageID: 285077},
			Date:                 time.Date(2022, 12, 18, 15, 0, 0, 0, time.UTC),
			LocalDate:            time.Date(2022, 12, 18, 18, 0, 0, 0, time.UTC),
			HomeTeam:             football.MatchTeam{TeamID: 1},
			AwayTeam:             football.MatchTeam{TeamID: 2},
			RegularScore:         football.Score{Home: 3, Away: 3},
			PenaltyShootoutScore: &football.Score{Home: 4, Away: 2},
			Stadium:              football.Stadium{StadiumID: 1},
			WinnerID:             new(uint(1)),
			MatchStatus:          football.MatchStatusPlayed,
			ResultType:           football.ResultTypePenaltyShootout,
			MatchNumber:          64,
		},
		{
			MatchKey:    football.MatchKey{MatchID: 30, CompetitionID: 17, SeasonID: 255711, StageID: 285077},
			Date:        time.Date(2026, 7, 19, 19, 0, 0, 0, time.UTC),
			LocalDate:   time.Date(2026, 7, 19, 15, 0, 0, 0, time.UTC),
			HomeTeam:    football.MatchTeam{TeamID: 1},
			AwayTeam:    football.MatchTeam{TeamID: 2},
			Stadium:     football.Stadium{StadiumID: 1},
			MatchStatus: football.MatchStatusToBePlayed,
			ResultType:  football.ResultTypeUnknown,
			MatchNumber: 104,
		},
	}

	if err := repository.SaveMatches(ctx, matches); err != nil {
		t.Fatal(err)
	}

	testdb.Exec(t, db, `INSERT INTO match_goal (match_id, competition_id, season_id, stage_id, group_id, team_id, sequence, player_id, player_team_id, type, minute, period) VALUES
		(10, 17, 255711, 285077, NULL, 1, 0, 10, 1, 'Goal', '23''', 'FirstHalf'),
		(10, 17, 255711, 285077, NULL, 1, 1, 11, 2, 'Own', '40''', 'FirstHalf'),
		(20, 17, 255711, 285077, NULL, 1, 0, 10, 1, 'Penalty', '23''', 'FirstHalf'),
		(20, 17, 255711, 285077, NULL, 1, 1, 10, 1, 'Penalty', '120''', 'PenaltyShootout')`)
}

func mustSaveTeam(t *testing.T, repository *database.Postgres, id uint, country, name string, gender football.Gender, ageType football.AgeType) {
	t.Helper()

	if err := repository.SaveTeam(context.Background(), football.Team{
		TeamID:            id,
		CountryCode:       country,
		AssociationCode:   country,
		ConfederationCode: "FIFA",
		Name:              name,
		Gender:            gender,
		AgeType:           ageType,
	}); err != nil {
		t.Fatal(err)
	}
}

func assertHeadToHeadSummary(t *testing.T, got football.HeadToHead) {
	t.Helper()

	if got.MatchesPlayed != 4 || got.Draws != 1 || got.TotalGoals != 17 || got.GoalsPerMatch != 4.25 {
		t.Errorf("summary = (played:%d draws:%d goals:%d gpm:%v), want (4, 1, 17, 4.25)",
			got.MatchesPlayed, got.Draws, got.TotalGoals, got.GoalsPerMatch)
	}

	if len(got.Competitions) != 1 || got.Competitions[0].MatchesPlayed != 4 || got.Competitions[0].Draws != 1 {
		t.Errorf("competitions = %+v, want 1 competition with 4 matches and 1 draw", got.Competitions)
	}

	if len(got.TopScorers) != 2 || got.TopScorers[0].Goals != 5 {
		t.Errorf("top scorers = %+v, want 2 scorers starting with Mbappe (5)", got.TopScorers)
	}
}

func assertHeadToHeadSides(t *testing.T, got football.HeadToHead) {
	t.Helper()

	if got.TeamA.Wins != 2 || got.TeamA.PenaltyShootoutWins != 1 || got.TeamA.GoalsFor != 9 || got.TeamA.GoalsAgainst != 8 || got.TeamA.CleanSheets != 1 {
		t.Errorf("team A = %+v, want 2W 1PSO 9GF 8GA 1CS", got.TeamA)
	}

	if got.TeamB.Wins != 1 || got.TeamB.PenaltyShootoutWins != 0 || got.TeamB.GoalsFor != 8 || got.TeamB.GoalsAgainst != 9 || got.TeamB.CleanSheets != 0 {
		t.Errorf("team B = %+v, want 1W 0PSO 8GF 9GA 0CS", got.TeamB)
	}

	if wantFormA := []string{"D", "L", "W", "W"}; !slices.Equal(got.TeamA.Form, wantFormA) {
		t.Errorf("team A form = %v, want %v", got.TeamA.Form, wantFormA)
	}

	if wantFormB := []string{"D", "W", "L", "L"}; !slices.Equal(got.TeamB.Form, wantFormB) {
		t.Errorf("team B form = %v, want %v", got.TeamB.Form, wantFormB)
	}
}

func assertHeadToHeadHighlights(t *testing.T, got football.HeadToHead) {
	t.Helper()

	// Tie-breaker: all three wins have margin 1; France 4-3 (4 winner goals) beats Argentina 2-1 (2) and 1-0 (1).
	if got.BiggestWin == nil || got.BiggestWin.MatchID != 300 {
		t.Errorf("biggest win = %+v, want match 300 (France 4-3)", got.BiggestWin)
	}

	// Argentina's biggest win: 2-1 beats 1-0 (same margin 1, more winner goals).
	if got.TeamA.BiggestWin == nil || got.TeamA.BiggestWin.MatchID != 200 {
		t.Errorf("team A biggest win = %+v, want match 200 (Argentina 2-1)", got.TeamA.BiggestWin)
	}

	if got.TeamB.BiggestWin == nil || got.TeamB.BiggestWin.MatchID != 300 {
		t.Errorf("team B biggest win = %+v, want match 300 (France 4-3)", got.TeamB.BiggestWin)
	}

	if got.LastMatch == nil || got.LastMatch.MatchID != 400 || got.FirstMatch == nil || got.FirstMatch.MatchID != 100 {
		t.Errorf("first/last = (%+v, %+v), want (100, 400)", got.FirstMatch, got.LastMatch)
	}

	if len(got.RecentMatches) != 2 || got.RecentMatches[0].MatchID != 400 || got.RecentMatches[1].MatchID != 300 {
		t.Errorf("recent matches = %+v, want [400, 300]", got.RecentMatches)
	}
}
