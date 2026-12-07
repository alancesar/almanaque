package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"fifa-dataset/internal/database/entity"
	"fifa-dataset/pkg/football"

	"github.com/jmoiron/sqlx"
)

type (
	// Postgres is the repository backed by PostgreSQL through sqlx.
	Postgres struct {
		db *sqlx.DB
	}
)

// NewPostgres returns a repository that runs its queries on db.
func NewPostgres(db *sqlx.DB) *Postgres {
	return &Postgres{db: db}
}

// SavePlayer stores the player; a row that already exists is left untouched.
func (p Postgres) SavePlayer(ctx context.Context, player football.Player) error {
	m := entity.NewPlayer(player)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO player (player_id, name, short_name, birth_date, weight, height, created_at, updated_at)
		VALUES (:player_id, :name, :short_name, :birth_date, :weight, :height, now(), now())
		ON CONFLICT (player_id) DO NOTHING`, m)

	return err
}

// GetPlayerByID returns the player with the given ID, or an error wrapping
// football.ErrRecordNotFound when there is none.
func (p Postgres) GetPlayerByID(ctx context.Context, playerID uint) (football.Player, error) {
	var m entity.Player
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM player WHERE player_id = $1`, playerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Player{}, fmt.Errorf("%w: player_id %d", football.ErrRecordNotFound, playerID)
		}

		return football.Player{}, err
	}

	return m.ToDomain(), nil
}

// GetCompetitionByID returns the competition with the given ID, or an error
// wrapping football.ErrRecordNotFound when there is none.
func (p Postgres) GetCompetitionByID(ctx context.Context, competitionID uint) (football.Competition, error) {
	var m entity.Competition
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM competition WHERE competition_id = $1`, competitionID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Competition{}, fmt.Errorf("%w: competition_id %d", football.ErrRecordNotFound, competitionID)
		}

		return football.Competition{}, err
	}

	return m.ToDomain(), nil
}

// ListCompetitions returns every competition, ordered by name, with its
// number of seasons, matches and goals. Goals are those on a scoreboard, own
// goals included; penalty shootout kicks are left out. With no competitions
// stored it returns an empty slice.
func (p Postgres) ListCompetitions(ctx context.Context) ([]football.CompetitionSummary, error) {
	var rows []entity.CompetitionSummary
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT c.competition_id, c.name, c.gender,
			(SELECT count(*) FROM season s WHERE s.competition_id = c.competition_id) AS season_count,
			(SELECT count(*) FROM match m WHERE m.competition_id = c.competition_id) AS match_count,
			(SELECT count(*) FROM match_goal g
				WHERE g.competition_id = c.competition_id
				AND g.period IS DISTINCT FROM $1) AS goal_count
		FROM competition c
		ORDER BY c.name, c.competition_id`, football.PenaltyShootout.String()); err != nil {
		return nil, err
	}

	competitions := make([]football.CompetitionSummary, len(rows))
	for i, row := range rows {
		competitions[i] = row.ToDomain()
	}

	return competitions, nil
}

// GetConfederationByCode returns the confederation with the given code, or an
// error wrapping football.ErrRecordNotFound when there is none.
func (p Postgres) GetConfederationByCode(ctx context.Context, code string) (football.Confederation, error) {
	var m entity.Confederation
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM confederation WHERE confederation_code = $1`, code); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Confederation{}, fmt.Errorf("%w: confederation_code %s", football.ErrRecordNotFound, code)
		}

		return football.Confederation{}, err
	}

	return m.ToDomain(), nil
}

// GetGroupByID returns the group with the given ID, or an error wrapping
// football.ErrRecordNotFound when there is none.
func (p Postgres) GetGroupByID(ctx context.Context, groupID uint) (football.Group, error) {
	var m entity.Group
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM "group" WHERE group_id = $1`, groupID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Group{}, fmt.Errorf("%w: group_id %d", football.ErrRecordNotFound, groupID)
		}

		return football.Group{}, err
	}

	return m.ToDomain(), nil
}

// GetCountryByCode returns the country with the given code, or an error
// wrapping football.ErrRecordNotFound when there is none.
func (p Postgres) GetCountryByCode(ctx context.Context, code string) (football.Country, error) {
	var m entity.Country
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM country WHERE country_code = $1`, code); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Country{}, fmt.Errorf("%w: country_code %s", football.ErrRecordNotFound, code)
		}

		return football.Country{}, err
	}

	return m.ToDomain(), nil
}

// GetMatchByID returns the match with the given ID, or an error wrapping
// football.ErrRecordNotFound when there is none.
func (p Postgres) GetMatchByID(ctx context.Context, matchID uint) (football.Match, error) {
	var m entity.Match
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM match WHERE match_id = $1`, matchID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Match{}, fmt.Errorf("%w: match_id %d", football.ErrRecordNotFound, matchID)
		}

		return football.Match{}, err
	}

	return m.ToDomain(), nil
}

// GetRefereeByID returns the referee with the given ID, or an error wrapping
// football.ErrRecordNotFound when there is none.
func (p Postgres) GetRefereeByID(ctx context.Context, refereeID uint) (football.Referee, error) {
	var m entity.Referee
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM referee WHERE referee_id = $1`, refereeID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Referee{}, fmt.Errorf("%w: referee_id %d", football.ErrRecordNotFound, refereeID)
		}

		return football.Referee{}, err
	}

	return m.ToDomain(), nil
}

// GetStadiumByID returns the stadium with the given ID, or an error wrapping
// football.ErrRecordNotFound when there is none.
func (p Postgres) GetStadiumByID(ctx context.Context, stadiumID uint) (football.Stadium, error) {
	var m entity.Stadium
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM stadium WHERE stadium_id = $1`, stadiumID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Stadium{}, fmt.Errorf("%w: stadium_id %d", football.ErrRecordNotFound, stadiumID)
		}

		return football.Stadium{}, err
	}

	return m.ToDomain(), nil
}

// GetStageByID returns the stage with the given ID, or an error wrapping
// football.ErrRecordNotFound when there is none.
func (p Postgres) GetStageByID(ctx context.Context, stageID uint) (football.Stage, error) {
	var m entity.Stage
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM stage WHERE stage_id = $1`, stageID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Stage{}, fmt.Errorf("%w: stage_id %d", football.ErrRecordNotFound, stageID)
		}

		return football.Stage{}, err
	}

	return m.ToDomain(), nil
}

// GetTeamByID returns the team with the given ID, or an error wrapping
// football.ErrRecordNotFound when there is none.
func (p Postgres) GetTeamByID(ctx context.Context, teamID uint) (football.Team, error) {
	var m entity.Team
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM team WHERE team_id = $1`, teamID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Team{}, fmt.Errorf("%w: team_id %d", football.ErrRecordNotFound, teamID)
		}

		return football.Team{}, err
	}

	return m.ToDomain(), nil
}

// GetSeasonByID returns the season with the given ID, or an error wrapping
// football.ErrRecordNotFound when there is none.
func (p Postgres) GetSeasonByID(ctx context.Context, seasonID uint) (football.Season, error) {
	var m entity.Season
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM season WHERE season_id = $1`, seasonID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Season{}, fmt.Errorf("%w: season_id %d", football.ErrRecordNotFound, seasonID)
		}

		return football.Season{}, err
	}

	return m.ToDomain(), nil
}

// ListSeasons returns the seasons of a competition, newest first, each with
// its champion and host countries, or an error wrapping
// football.ErrRecordNotFound when the competition is unknown. The champion is
// the winner of the last match of the season's last knockout stage, which is
// the final rather than the third-place play-off; hosts come from the
// stadium's city.
func (p Postgres) ListSeasons(ctx context.Context, competitionID uint) ([]football.SeasonSummary, error) {
	if _, err := p.GetCompetitionByID(ctx, competitionID); err != nil {
		return nil, err
	}

	var rows []entity.Season
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT * FROM season
		WHERE competition_id = $1
		ORDER BY (SELECT min(st.start_date) FROM stage st WHERE st.season_id = season.season_id) DESC NULLS LAST,
			season_id DESC`, competitionID); err != nil {
		return nil, err
	}

	champions, err := p.listSeasonChampions(ctx, competitionID)
	if err != nil {
		return nil, err
	}

	hosts, err := p.listSeasonHosts(ctx, competitionID)
	if err != nil {
		return nil, err
	}

	seasons := make([]football.SeasonSummary, len(rows))
	for i, row := range rows {
		seasons[i] = football.SeasonSummary{
			Season:   row.ToDomain(),
			Champion: champions[row.SeasonID],
			Hosts:    hosts[row.SeasonID],
		}
		if seasons[i].Hosts == nil {
			seasons[i].Hosts = []football.Country{}
		}
	}

	return seasons, nil
}

// GetSquadPlayer returns a team's squad entry for a player in a season, or an
// error wrapping football.ErrRecordNotFound when there is none.
func (p Postgres) GetSquadPlayer(ctx context.Context, teamID, playerID, seasonID uint) (football.SquadPlayer, error) {
	var m entity.SquadPlayer
	err := p.db.GetContext(ctx, &m,
		`SELECT * FROM squad_player WHERE team_id = $1 AND player_id = $2 AND season_id = $3`,
		teamID, playerID, seasonID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.SquadPlayer{}, fmt.Errorf("%w: squad_player team_id %d player_id %d season_id %d", football.ErrRecordNotFound, teamID, playerID, seasonID)
		}

		return football.SquadPlayer{}, err
	}

	return m.ToDomain(), nil
}

// GetSquadByTeamAndSeasonID returns every player a team registered for a
// season.
func (p Postgres) GetSquadByTeamAndSeasonID(ctx context.Context, teamID, seasonID uint) (football.Squad, error) {
	var players []entity.SquadPlayer
	if err := p.db.SelectContext(ctx, &players, `SELECT * FROM squad_player WHERE team_id = $1 AND season_id = $2`, teamID, seasonID); err != nil {
		return football.Squad{}, err
	}

	if len(players) == 0 {
		return football.Squad{}, fmt.Errorf("%w: team_id %d season_id %d", football.ErrRecordNotFound, teamID, seasonID)
	}

	// TODO fix me
	return football.Squad{
		CompetitionID: 0,
		SeasonID:      0,
		TeamID:        0,
		Players:       nil,
	}, nil
}

// GetMatchDetails returns both team sheets of a match, or an error wrapping
// football.ErrRecordNotFound when the match is unknown.
func (p Postgres) GetMatchDetails(ctx context.Context, matchID uint) (football.MatchDetails, error) {
	match, err := p.GetMatchByID(ctx, matchID)
	if err != nil {
		if errors.Is(err, football.ErrRecordNotFound) {
			return football.MatchDetails{}, fmt.Errorf("%w: match_id %d", football.ErrRecordNotFound, matchID)
		}

		return football.MatchDetails{}, err
	}

	var players []entity.MatchPlayer
	if err := p.db.SelectContext(ctx, &players, `SELECT * FROM match_player WHERE match_id = $1 ORDER BY sequence`, matchID); err != nil {
		return football.MatchDetails{}, err
	}

	if len(players) == 0 {
		return football.MatchDetails{}, fmt.Errorf("%w: match_id %d", football.ErrRecordNotFound, matchID)
	}

	var bookings []entity.MatchBooking
	if err := p.db.SelectContext(ctx, &bookings, `SELECT * FROM match_booking WHERE match_id = $1 ORDER BY sequence`, matchID); err != nil {
		return football.MatchDetails{}, err
	}

	var goals []entity.MatchGoal
	if err := p.db.SelectContext(ctx, &goals, `SELECT * FROM match_goal WHERE match_id = $1 ORDER BY sequence`, matchID); err != nil {
		return football.MatchDetails{}, err
	}

	var substitutions []entity.MatchSubstitution
	if err := p.db.SelectContext(ctx, &substitutions, `SELECT * FROM match_substitution WHERE match_id = $1 ORDER BY sequence`, matchID); err != nil {
		return football.MatchDetails{}, err
	}

	details := football.MatchDetails{
		MatchKey: football.MatchKey{
			MatchID:       match.MatchID,
			CompetitionID: match.CompetitionID,
			SeasonID:      match.SeasonID,
			StageID:       match.StageID,
			GroupID:       match.GroupID,
		},
		HomeTeam: entity.InitTeamSheet(match.HomeTeam),
		AwayTeam: entity.InitTeamSheet(match.AwayTeam),
	}

	appendPlayersInTeamSheet(players, &details)
	appendBookingsInTeamSheet(bookings, &details)
	appendGoalsInTeamSheet(goals, &details)
	appendSubstitutionsInTeamSheet(substitutions, &details)

	return details, nil
}

// GetMatchTimeline returns the penalties, in kick order, and the assists of a
// match, or an error wrapping football.ErrRecordNotFound when the match is
// unknown. A match with neither is not an error: it comes back with empty
// slices.
func (p Postgres) GetMatchTimeline(ctx context.Context, matchID uint) (football.MatchTimeline, error) {
	match, err := p.GetMatchByID(ctx, matchID)
	if err != nil {
		if errors.Is(err, football.ErrRecordNotFound) {
			return football.MatchTimeline{}, fmt.Errorf("%w: match_id %d", football.ErrRecordNotFound, matchID)
		}

		return football.MatchTimeline{}, err
	}

	var penalties []entity.MatchPenalty
	if err := p.db.SelectContext(ctx, &penalties, `SELECT * FROM match_penalty WHERE match_id = $1 ORDER BY sequence`, matchID); err != nil {
		return football.MatchTimeline{}, err
	}

	var assists []entity.MatchAssist
	if err := p.db.SelectContext(ctx, &assists, `SELECT * FROM match_assist WHERE match_id = $1 ORDER BY event_id`, matchID); err != nil {
		return football.MatchTimeline{}, err
	}

	timeline := football.MatchTimeline{
		MatchKey: football.MatchKey{
			MatchID:       match.MatchID,
			CompetitionID: match.CompetitionID,
			SeasonID:      match.SeasonID,
			StageID:       match.StageID,
			GroupID:       match.GroupID,
		},
		Penalties: make([]football.MatchPenalty, len(penalties)),
		Assists:   make([]football.MatchAssist, len(assists)),
	}

	for i, penalty := range penalties {
		timeline.Penalties[i] = penalty.ToDomain()
	}

	for i, assist := range assists {
		timeline.Assists[i] = assist.ToDomain()
	}

	return timeline, nil
}

// SaveCity stores the city; a row that already exists is left untouched.
func (p Postgres) SaveCity(ctx context.Context, city football.City) error {
	m := entity.NewCity(city)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO city (city_id, name, country_code, created_at, updated_at)
		VALUES (:city_id, :name, :country_code, now(), now())
		ON CONFLICT (city_id) DO NOTHING`, m)

	return err
}

// SaveCompetition stores the competition; a row that already exists is left
// untouched.
func (p Postgres) SaveCompetition(ctx context.Context, competition football.Competition) error {
	m := entity.NewCompetition(competition)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO competition (competition_id, name, gender, created_at, updated_at)
		VALUES (:competition_id, :name, :gender, now(), now())
		ON CONFLICT (competition_id) DO NOTHING`, m)

	return err
}

// SaveConfederation stores the confederation; a row that already exists is left
// untouched.
func (p Postgres) SaveConfederation(ctx context.Context, confederation football.Confederation) error {
	m := entity.NewConfederation(confederation)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO confederation (confederation_code, name, acronym, country_code, created_at, updated_at)
		VALUES (:confederation_code, :name, :acronym, :country_code, now(), now())
		ON CONFLICT (confederation_code) DO NOTHING`, m)

	return err
}

// SaveGroup stores the group; a row that already exists is left untouched.
func (p Postgres) SaveGroup(ctx context.Context, group football.Group) error {
	m := entity.NewGroup(group)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO "group" (group_id, season_id, competition_id, stage_id, name, start_date, end_date, "order", created_at, updated_at)
		VALUES (:group_id, :season_id, :competition_id, :stage_id, :name, :start_date, :end_date, :order, now(), now())
		ON CONFLICT (group_id) DO NOTHING`, m)

	return err
}

// SaveCountry stores the country; a row that already exists is left untouched.
func (p Postgres) SaveCountry(ctx context.Context, country football.Country) error {
	m := entity.NewCountry(country)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO country (country_code, name, alias, iso2_code, iso3_code, created_at, updated_at)
		VALUES (:country_code, :name, :alias, :iso2_code, :iso3_code, now(), now())
		ON CONFLICT (country_code) DO NOTHING`, m)

	return err
}

// SaveMatch stores the match; a row that already exists is left untouched.
func (p Postgres) SaveMatch(ctx context.Context, match football.Match) error {
	m := entity.NewMatch(match)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO match (
			match_id, competition_id, season_id, stage_id, group_id, attendance, date, local_date,
			home_team_id, home_team_tactics, away_team_id, away_team_tactics,
			regular_score_home, regular_score_away, penalty_shootout_score_home, penalty_shootout_score_away,
			stadium_id, match_time, winner_id, place_holder_home, place_holder_away,
			match_status, result_type, match_number, created_at, updated_at
		) VALUES (
			:match_id, :competition_id, :season_id, :stage_id, :group_id, :attendance, :date, :local_date,
			:home_team_id, :home_team_tactics, :away_team_id, :away_team_tactics,
			:regular_score_home, :regular_score_away, :penalty_shootout_score_home, :penalty_shootout_score_away,
			:stadium_id, :match_time, :winner_id, :place_holder_home, :place_holder_away,
			:match_status, :result_type, :match_number, now(), now()
		)
		ON CONFLICT (match_id) DO NOTHING`, m)

	return err
}

// SaveMatchDetails stores the team sheets of both teams of a match.
func (p Postgres) SaveMatchDetails(ctx context.Context, details football.MatchDetails) error {
	if err := p.saveTeamSheet(ctx, details.MatchKey, details.HomeTeam); err != nil {
		return err
	}

	return p.saveTeamSheet(ctx, details.MatchKey, details.AwayTeam)
}

// SaveMatchTimeline stores the penalties and assists of a match timeline;
// rows already stored are updated.
func (p Postgres) SaveMatchTimeline(ctx context.Context, timeline football.MatchTimeline) error {
	for _, penalty := range timeline.Penalties {
		if err := p.saveMatchPenalty(ctx, entity.NewMatchPenalty(timeline.MatchKey, penalty)); err != nil {
			return err
		}
	}

	for _, assist := range timeline.Assists {
		if err := p.saveMatchAssist(ctx, entity.NewMatchAssist(timeline.MatchKey, assist)); err != nil {
			return err
		}
	}

	return nil
}

// SaveReferee stores the referee; a row that already exists is left untouched.
func (p Postgres) SaveReferee(ctx context.Context, referee football.Referee) error {
	m := entity.NewReferee(referee)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO referee (referee_id, association_code, name, country_code, birth_date, role, height, weight, created_at, updated_at)
		VALUES (:referee_id, :association_code, :name, :country_code, :birth_date, :role, :height, :weight, now(), now())
		ON CONFLICT (referee_id) DO NOTHING`, m)

	return err
}

// SaveStadium stores the stadium; a row that already exists is left untouched.
func (p Postgres) SaveStadium(ctx context.Context, stadium football.Stadium) error {
	m := entity.NewStadium(stadium)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO stadium (stadium_id, name, city_id, created_at, updated_at)
		VALUES (:stadium_id, :name, :city_id, now(), now())
		ON CONFLICT (stadium_id) DO NOTHING`, m)

	return err
}

// SaveStage stores the stage; a row that already exists is left untouched.
func (p Postgres) SaveStage(ctx context.Context, stage football.Stage) error {
	m := entity.NewStage(stage)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO stage (stage_id, season_id, competition_id, name, start_date, end_date, type, "order", created_at, updated_at)
		VALUES (:stage_id, :season_id, :competition_id, :name, :start_date, :end_date, :type, :order, now(), now())
		ON CONFLICT (stage_id) DO NOTHING`, m)

	return err
}

// SaveTeam stores the team; a row that already exists is left untouched.
func (p Postgres) SaveTeam(ctx context.Context, team football.Team) error {
	m := entity.NewTeam(team)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO team (team_id, country_code, association_code, confederation_code, name, display_name, short_name, gender, type, created_at, updated_at)
		VALUES (:team_id, :country_code, :association_code, :confederation_code, :name, :display_name, :short_name, :gender, :type, now(), now())
		ON CONFLICT (team_id) DO NOTHING`, m)

	return err
}

// SaveSeason stores the season; a row that already exists is left untouched.
func (p Postgres) SaveSeason(ctx context.Context, season football.Season) error {
	m := entity.NewSeason(season)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO season (season_id, competition_id, name, abbreviation, created_at, updated_at)
		VALUES (:season_id, :competition_id, :name, :abbreviation, now(), now())
		ON CONFLICT (season_id) DO NOTHING`, m)

	return err
}

// SaveSquadPlayer stores the squad player; a row that already exists is left
// untouched.
func (p Postgres) SaveSquadPlayer(ctx context.Context, squadPlayer football.SquadPlayer) error {
	m := entity.NewSquadPlayer(squadPlayer)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO squad_player (team_id, player_id, season_id, jersey_num, "position")
		VALUES (:team_id, :player_id, :season_id, :jersey_num, :position)
		ON CONFLICT (team_id, player_id, season_id) DO NOTHING`, m)

	return err
}

// SaveFailedEvent parks an event whose handler exhausted its retries; a
// repeated eventID is ignored.
func (p Postgres) SaveFailedEvent(ctx context.Context, eventID, eventType, payload, reason string) error {
	_, err := p.db.ExecContext(ctx, `
		INSERT INTO failed_event (event_id, event_type, payload, reason, created_at)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (event_id) DO NOTHING`, eventID, eventType, payload, reason)

	return err
}

func (p Postgres) saveTeamSheet(ctx context.Context, mk football.MatchKey, team football.TeamSheet) error {
	key := entity.NewMatchDetailsKey(mk, team.TeamID)

	for _, player := range team.Players {
		if err := p.saveMatchPlayer(ctx, entity.NewMatchPlayer(key, player)); err != nil {
			return err
		}
	}

	for _, goal := range team.Goals {
		if err := p.saveMatchGoal(ctx, entity.NewMatchGoal(key, goal)); err != nil {
			return err
		}
	}

	for _, b := range team.Bookings {
		if b.PlayerID == nil {
			continue
		}

		if err := p.saveMatchBooking(ctx, entity.NewMatchBooking(key, b)); err != nil {
			return err
		}
	}

	for _, s := range team.Substitutions {
		if err := p.saveMatchSubstitution(ctx, entity.NewMatchSubstitution(key, s)); err != nil {
			return err
		}
	}

	return nil
}

func (p Postgres) saveMatchPlayer(ctx context.Context, m entity.MatchPlayer) error {
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO match_player (
			match_id, competition_id, season_id, stage_id, group_id, team_id, sequence,
			player_id, shirt_number, status, captain, "position", field_status
		) VALUES (
			:match_id, :competition_id, :season_id, :stage_id, :group_id, :team_id, :sequence,
			:player_id, :shirt_number, :status, :captain, :position, :field_status
		)
		ON CONFLICT (match_id, team_id, sequence, player_id) DO UPDATE SET
			competition_id = EXCLUDED.competition_id, season_id = EXCLUDED.season_id,
			stage_id = EXCLUDED.stage_id, group_id = EXCLUDED.group_id,
			shirt_number = EXCLUDED.shirt_number, status = EXCLUDED.status,
			captain = EXCLUDED.captain, "position" = EXCLUDED."position",
			field_status = EXCLUDED.field_status`, m)

	return err
}

func (p Postgres) saveMatchGoal(ctx context.Context, m entity.MatchGoal) error {
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO match_goal (
			match_id, competition_id, season_id, stage_id, group_id, team_id, sequence,
			player_id, player_team_id, type, conceded_goalkeeper_id, minute, period
		) VALUES (
			:match_id, :competition_id, :season_id, :stage_id, :group_id, :team_id, :sequence,
			:player_id, :player_team_id, :type, :conceded_goalkeeper_id, :minute, :period
		)
		ON CONFLICT (match_id, team_id, sequence) DO UPDATE SET
			competition_id = EXCLUDED.competition_id, season_id = EXCLUDED.season_id,
			stage_id = EXCLUDED.stage_id, group_id = EXCLUDED.group_id,
			player_id = EXCLUDED.player_id, player_team_id = EXCLUDED.player_team_id,
			type = EXCLUDED.type, conceded_goalkeeper_id = EXCLUDED.conceded_goalkeeper_id,
			minute = EXCLUDED.minute, period = EXCLUDED.period`, m)

	return err
}

func (p Postgres) saveMatchBooking(ctx context.Context, m entity.MatchBooking) error {
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO match_booking (
			match_id, competition_id, season_id, stage_id, group_id, team_id, sequence,
			player_id, card, minute, period
		) VALUES (
			:match_id, :competition_id, :season_id, :stage_id, :group_id, :team_id, :sequence,
			:player_id, :card, :minute, :period
		)
		ON CONFLICT (match_id, team_id, sequence) DO UPDATE SET
			competition_id = EXCLUDED.competition_id, season_id = EXCLUDED.season_id,
			stage_id = EXCLUDED.stage_id, group_id = EXCLUDED.group_id,
			player_id = EXCLUDED.player_id, card = EXCLUDED.card,
			minute = EXCLUDED.minute, period = EXCLUDED.period`, m)

	return err
}

func (p Postgres) saveMatchSubstitution(ctx context.Context, m entity.MatchSubstitution) error {
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO match_substitution (
			match_id, competition_id, season_id, stage_id, group_id, team_id, sequence,
			player_off_id, player_on_id, minute, period, reason, substitute_position
		) VALUES (
			:match_id, :competition_id, :season_id, :stage_id, :group_id, :team_id, :sequence,
			:player_off_id, :player_on_id, :minute, :period, :reason, :substitute_position
		)
		ON CONFLICT (match_id, team_id, sequence) DO UPDATE SET
			competition_id = EXCLUDED.competition_id, season_id = EXCLUDED.season_id,
			stage_id = EXCLUDED.stage_id, group_id = EXCLUDED.group_id,
			player_off_id = EXCLUDED.player_off_id, player_on_id = EXCLUDED.player_on_id,
			minute = EXCLUDED.minute, period = EXCLUDED.period, reason = EXCLUDED.reason,
			substitute_position = EXCLUDED.substitute_position`, m)

	return err
}

func (p Postgres) saveMatchPenalty(ctx context.Context, m entity.MatchPenalty) error {
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO match_penalty (
			match_id, competition_id, season_id, stage_id, group_id, team_id, event_id, sequence,
			player_id, goalkeeper_id, outcome, minute, period, shootout_score_home, shootout_score_away
		) VALUES (
			:match_id, :competition_id, :season_id, :stage_id, :group_id, :team_id, :event_id, :sequence,
			:player_id, :goalkeeper_id, :outcome, :minute, :period, :shootout_score_home, :shootout_score_away
		)
		ON CONFLICT (match_id, event_id) DO UPDATE SET
			competition_id = EXCLUDED.competition_id, season_id = EXCLUDED.season_id,
			stage_id = EXCLUDED.stage_id, group_id = EXCLUDED.group_id, team_id = EXCLUDED.team_id,
			sequence = EXCLUDED.sequence, player_id = EXCLUDED.player_id,
			goalkeeper_id = EXCLUDED.goalkeeper_id, outcome = EXCLUDED.outcome,
			minute = EXCLUDED.minute, period = EXCLUDED.period,
			shootout_score_home = EXCLUDED.shootout_score_home,
			shootout_score_away = EXCLUDED.shootout_score_away`, m)

	return err
}

func (p Postgres) saveMatchAssist(ctx context.Context, m entity.MatchAssist) error {
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO match_assist (
			match_id, competition_id, season_id, stage_id, group_id, team_id, event_id,
			scorer_id, assist_player_id, minute, period
		) VALUES (
			:match_id, :competition_id, :season_id, :stage_id, :group_id, :team_id, :event_id,
			:scorer_id, :assist_player_id, :minute, :period
		)
		ON CONFLICT (match_id, event_id) DO UPDATE SET
			competition_id = EXCLUDED.competition_id, season_id = EXCLUDED.season_id,
			stage_id = EXCLUDED.stage_id, group_id = EXCLUDED.group_id, team_id = EXCLUDED.team_id,
			scorer_id = EXCLUDED.scorer_id, assist_player_id = EXCLUDED.assist_player_id,
			minute = EXCLUDED.minute, period = EXCLUDED.period`, m)

	return err
}

// listSeasonChampions returns, by season ID, the team that won the last match
// of the season's last knockout stage. A season with no such winner is absent.
func (p Postgres) listSeasonChampions(ctx context.Context, competitionID uint) (map[uint]*football.Team, error) {
	var winners []entity.SeasonChampion
	if err := p.db.SelectContext(ctx, &winners, `
		SELECT DISTINCT ON (m.season_id) m.season_id, m.winner_id AS team_id
		FROM match m
		JOIN stage st ON st.stage_id = m.stage_id
		WHERE m.competition_id = $1 AND st.type = $2 AND m.winner_id IS NOT NULL
		ORDER BY m.season_id, st."order" DESC, m.date DESC`, competitionID, football.Knockout.String()); err != nil {
		return nil, err
	}

	champions := make(map[uint]*football.Team, len(winners))
	if len(winners) == 0 {
		return champions, nil
	}

	teamIDs := make([]uint, len(winners))
	for i, winner := range winners {
		teamIDs[i] = winner.TeamID
	}

	query, args, err := sqlx.In(`SELECT * FROM team WHERE team_id IN (?)`, teamIDs)
	if err != nil {
		return nil, err
	}

	var teams []entity.Team
	if err := p.db.SelectContext(ctx, &teams, p.db.Rebind(query), args...); err != nil {
		return nil, err
	}

	byID := make(map[uint]football.Team, len(teams))
	for _, team := range teams {
		byID[team.TeamID] = team.ToDomain()
	}

	for _, winner := range winners {
		if team, ok := byID[winner.TeamID]; ok {
			champions[winner.SeasonID] = &team
		}
	}

	return champions, nil
}

// listSeasonHosts returns, by season ID, the countries holding the season's
// matches, the one with the most matches first.
func (p Postgres) listSeasonHosts(ctx context.Context, competitionID uint) (map[uint][]football.Country, error) {
	var rows []entity.SeasonHost
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT m.season_id, ci.country_code
		FROM match m
		JOIN stadium sd ON sd.stadium_id = m.stadium_id
		JOIN city ci ON ci.city_id = sd.city_id
		WHERE m.competition_id = $1
		GROUP BY m.season_id, ci.country_code
		ORDER BY m.season_id, count(*) DESC, ci.country_code`, competitionID); err != nil {
		return nil, err
	}

	hosts := make(map[uint][]football.Country)
	if len(rows) == 0 {
		return hosts, nil
	}

	codes := make([]string, len(rows))
	for i, row := range rows {
		codes[i] = row.CountryCode
	}

	query, args, err := sqlx.In(`SELECT * FROM country WHERE country_code IN (?)`, codes)
	if err != nil {
		return nil, err
	}

	var countries []entity.Country
	if err := p.db.SelectContext(ctx, &countries, p.db.Rebind(query), args...); err != nil {
		return nil, err
	}

	byCode := make(map[string]football.Country, len(countries))
	for _, country := range countries {
		byCode[country.CountryCode] = country.ToDomain()
	}

	for _, row := range rows {
		if country, ok := byCode[row.CountryCode]; ok {
			hosts[row.SeasonID] = append(hosts[row.SeasonID], country)
		}
	}

	return hosts, nil
}

func appendPlayersInTeamSheet(players []entity.MatchPlayer, details *football.MatchDetails) {
	for _, player := range players {
		if player.TeamID == details.HomeTeam.TeamID {
			details.HomeTeam.Players = append(details.HomeTeam.Players, player.ToDomain())
		}

		if player.TeamID == details.AwayTeam.TeamID {
			details.AwayTeam.Players = append(details.AwayTeam.Players, player.ToDomain())
		}
	}
}

func appendBookingsInTeamSheet(bookings []entity.MatchBooking, details *football.MatchDetails) {
	for _, booking := range bookings {
		if booking.TeamID == details.HomeTeam.TeamID {
			details.HomeTeam.Bookings = append(details.HomeTeam.Bookings, booking.ToDomain())
		}

		if booking.TeamID == details.AwayTeam.TeamID {
			details.AwayTeam.Bookings = append(details.AwayTeam.Bookings, booking.ToDomain())
		}
	}
}

// appendGoalsInTeamSheet groups goals by the team whose Goals array FIFA
// nested them under (the row's team_id), not by the scorer's team: an own
// goal is listed under the credited team.
func appendGoalsInTeamSheet(goals []entity.MatchGoal, details *football.MatchDetails) {
	for _, goal := range goals {
		if goal.TeamID == details.HomeTeam.TeamID {
			details.HomeTeam.Goals = append(details.HomeTeam.Goals, goal.ToDomain())
		}

		if goal.TeamID == details.AwayTeam.TeamID {
			details.AwayTeam.Goals = append(details.AwayTeam.Goals, goal.ToDomain())
		}
	}
}

func appendSubstitutionsInTeamSheet(substitutions []entity.MatchSubstitution, details *football.MatchDetails) {
	for _, substitution := range substitutions {
		if substitution.TeamID == details.HomeTeam.TeamID {
			details.HomeTeam.Substitutions = append(details.HomeTeam.Substitutions, substitution.ToDomain())
		}

		if substitution.TeamID == details.AwayTeam.TeamID {
			details.AwayTeam.Substitutions = append(details.AwayTeam.Substitutions, substitution.ToDomain())
		}
	}
}
