package testdb

import (
	"context"
	"testing"
	"time"

	"almanaque/internal/database"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

const (
	// RecomputeSeasonID is the season ID seeded by SeedRecomputeSeason.
	RecomputeSeasonID uint = 255711

	// RecomputeHomeID is the primary team ID seeded by SeedRecomputeSeason.
	RecomputeHomeID uint = 43922

	// RecomputeAwayID is the second team ID seeded by SeedRecomputeSeason.
	RecomputeAwayID uint = 43976

	// ScorerOne is a starter with two goals (one penalty) and one assist.
	ScorerOne uint = 1

	// ScorerTwo is a substitute with one goal in extra time.
	ScorerTwo uint = 2

	// OwnGoalPlayer recorded an own goal only.
	OwnGoalPlayer uint = 3

	// ShootoutPlayer took penalty shootout kicks only.
	ShootoutPlayer uint = 4

	// BenchPlayer is an unused substitute.
	BenchPlayer uint = 5
)

// SeedWorldCup stores the rows the season read-model tests hang off: Argentina
// (team 1), France (team 2) and Qatar (team 4) under the FIFA confederation,
// the World Cup, and its Qatar 2022 season (255711). It goes through the
// repository so that every column the entities scan is filled.
func SeedWorldCup(t *testing.T, repository *database.Postgres) {
	t.Helper()

	ctx := context.Background()

	for _, country := range []football.Country{
		{CountryCode: "ARG", Name: "Argentina", Alias: "Argentina", ISO2Code: "AR", ISO3Code: "ARG"},
		{CountryCode: "FRA", Name: "France", Alias: "France", ISO2Code: "FR", ISO3Code: "FRA"},
		{CountryCode: "QAT", Name: "Qatar", Alias: "Qatar", ISO2Code: "QA", ISO3Code: "QAT"},
	} {
		if err := repository.SaveCountry(ctx, country); err != nil {
			t.Fatal(err)
		}
	}

	if err := repository.SaveConfederation(ctx, football.Confederation{ConfederationCode: "FIFA", Name: "FIFA", Acronym: "FIFA", CountryCode: "ARG"}); err != nil {
		t.Fatal(err)
	}

	for _, team := range []football.Team{
		{TeamID: 1, CountryCode: "ARG", AssociationCode: "ARG", ConfederationCode: "FIFA", Name: "Argentina"},
		{TeamID: 2, CountryCode: "FRA", AssociationCode: "FRA", ConfederationCode: "FIFA", Name: "France"},
		{TeamID: 4, CountryCode: "QAT", AssociationCode: "QAT", ConfederationCode: "FIFA", Name: "Qatar"},
	} {
		if err := repository.SaveTeam(ctx, team); err != nil {
			t.Fatal(err)
		}
	}

	if err := repository.SaveCompetition(ctx, football.Competition{CompetitionID: 17, Name: "FIFA World Cup", Gender: football.Male}); err != nil {
		t.Fatal(err)
	}

	if err := repository.SaveSeason(ctx, football.Season{
		SeasonID: 255711, CompetitionID: 17, Name: "Qatar 2022", Abbreviation: "FWC 2022",
		StartDate: time.Date(2022, 11, 20, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2022, 12, 18, 0, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatal(err)
	}
}

// SaveReadModelMatch inserts a played 1-1 match between Argentina (1) and
// France (2) in Qatar 2022 (255711).
func SaveReadModelMatch(t *testing.T, repository *database.Postgres, matchID, stageID, attendance, number uint) {
	t.Helper()

	match := football.Match{
		MatchKey:     football.MatchKey{MatchID: matchID, CompetitionID: 17, SeasonID: 255711, StageID: stageID},
		Attendance:   attendance,
		HomeTeam:     football.MatchTeam{TeamID: 1},
		AwayTeam:     football.MatchTeam{TeamID: 2},
		MatchNumber:  number,
		RegularScore: football.Score{Home: 1, Away: 1},
	}
	if err := repository.SaveMatch(context.Background(), match); err != nil {
		t.Fatal(err)
	}
}

// SeedRecomputeSeason stores a season with three matches: 1 (2-1 after extra
// time, with an own goal), 2 (0-0, decided on penalties) and 3 (not played).
func SeedRecomputeSeason(t *testing.T, db *sqlx.DB) {
	t.Helper()

	Exec(t, db, `INSERT INTO country (country_code, name) VALUES ('BRA', 'Brazil')`)
	Exec(t, db, `INSERT INTO confederation (confederation_code, name, country_code) VALUES ('CONMEBOL', 'CONMEBOL', 'BRA')`)
	Exec(t, db, `INSERT INTO stadium (stadium_id, name) VALUES (0, 'Test Stadium')`)
	Exec(t, db, `INSERT INTO competition (competition_id, name) VALUES (17, 'FIFA World Cup')`)
	Exec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES ($1, 17, 'Qatar 2022')`, RecomputeSeasonID)
	Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name) VALUES (285073, $1, 17, 'Group')`, RecomputeSeasonID)

	for _, id := range []uint{RecomputeHomeID, RecomputeAwayID} {
		Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES ($1, 'BRA', 'CONMEBOL', 'Team')`, id)
	}

	for _, id := range []uint{ScorerOne, ScorerTwo, OwnGoalPlayer, ShootoutPlayer, BenchPlayer} {
		Exec(t, db, `INSERT INTO player (player_id, name) VALUES ($1, 'Player')`, id)
	}

	seedRecomputeMatches(t, db)
	seedRecomputeEvents(t, db)
}

func seedRecomputeMatches(t *testing.T, db *sqlx.DB) {
	t.Helper()

	match := `INSERT INTO match (match_id, competition_id, season_id, stage_id, date, local_date, home_team_id,
		away_team_id, regular_score_home, regular_score_away, penalty_shootout_score_home,
		penalty_shootout_score_away, stadium_id, match_status, attendance)
		VALUES ($1, 17, $2, 285073, $3, $3, $4, $5, $6, $7, $8, $9, 0, $10, $11)`
	Exec(t, db, match, 1, RecomputeSeasonID, "2022-11-20T16:00:00Z", RecomputeHomeID, RecomputeAwayID, 2, 1, nil, nil, "Played", 60000)
	Exec(t, db, match, 2, RecomputeSeasonID, "2022-11-21T16:00:00Z", RecomputeAwayID, RecomputeHomeID, 0, 0, 3, 2, "Played", 40000)
	Exec(t, db, match, 3, RecomputeSeasonID, "2022-11-22T16:00:00Z", RecomputeHomeID, RecomputeAwayID, 0, 0, nil, nil, "Scheduled", 0)
}

func seedRecomputeEvents(t *testing.T, db *sqlx.DB) {
	t.Helper()

	goal := `INSERT INTO match_goal (match_id, competition_id, season_id, stage_id, team_id, sequence, player_id,
		player_team_id, type, minute, period) VALUES ($1, 17, $2, 285073, $3, $4, $5, $6, $7, '1''', $8)`
	Exec(t, db, goal, 1, RecomputeSeasonID, RecomputeHomeID, 0, ScorerOne, RecomputeHomeID, "Goal", "FirstHalf")
	Exec(t, db, goal, 1, RecomputeSeasonID, RecomputeHomeID, 1, ScorerOne, RecomputeHomeID, "Penalty", "SecondHalf")
	Exec(t, db, goal, 1, RecomputeSeasonID, RecomputeAwayID, 0, ScorerTwo, RecomputeAwayID, "Goal", "ExtraFirstHalf")
	Exec(t, db, goal, 1, RecomputeSeasonID, RecomputeAwayID, 1, OwnGoalPlayer, RecomputeHomeID, "Own", "SecondHalf")
	Exec(t, db, goal, 2, RecomputeSeasonID, RecomputeHomeID, 0, ShootoutPlayer, RecomputeHomeID, "Penalty", "PenaltyShootout")
	Exec(t, db, goal, 2, RecomputeSeasonID, RecomputeAwayID, 0, ShootoutPlayer, RecomputeAwayID, "Penalty", "PenaltyShootout")

	booking := `INSERT INTO match_booking (match_id, competition_id, season_id, stage_id, team_id, sequence, player_id,
		card, minute, period) VALUES ($1, 17, $2, 285073, $3, $4, $5, $6, '1''', 'FirstHalf')`
	Exec(t, db, booking, 1, RecomputeSeasonID, RecomputeHomeID, 0, ScorerOne, "Yellow")
	Exec(t, db, booking, 1, RecomputeSeasonID, RecomputeHomeID, 1, ScorerOne, "DoubleYellow")
	Exec(t, db, booking, 2, RecomputeSeasonID, RecomputeAwayID, 0, ScorerTwo, "Red")

	// FIFA's 2026 lineups carry no field_status, so appearances come from the
	// starters plus the substitutions.
	player := `INSERT INTO match_player (match_id, competition_id, season_id, stage_id, team_id, sequence, player_id,
		status, field_status) VALUES (1, 17, $1, 285073, $2, $3, $4, $5, 'Unknown')`
	Exec(t, db, player, RecomputeSeasonID, RecomputeHomeID, 0, ScorerOne, "Start")
	Exec(t, db, player, RecomputeSeasonID, RecomputeAwayID, 0, OwnGoalPlayer, "Start")
	Exec(t, db, player, RecomputeSeasonID, RecomputeAwayID, 1, ScorerTwo, "Sub")
	Exec(t, db, player, RecomputeSeasonID, RecomputeAwayID, 2, BenchPlayer, "Sub")
	Exec(t, db, `INSERT INTO match_substitution (match_id, competition_id, season_id, stage_id, team_id, sequence,
		player_off_id, player_on_id) VALUES (1, 17, $1, 285073, $2, 0, $3, $4)`,
		RecomputeSeasonID, RecomputeAwayID, OwnGoalPlayer, ScorerTwo)

	Exec(t, db, `INSERT INTO match_assist (match_id, competition_id, season_id, stage_id, team_id, event_id,
		scorer_id, assist_player_id) VALUES (1, 17, $1, 285073, $2, 1, $3, $4)`,
		RecomputeSeasonID, RecomputeAwayID, ScorerTwo, ScorerOne)
}
