package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"

	"fifa-dataset/internal/database/entity"
	"fifa-dataset/pkg/football"

	"github.com/jmoiron/sqlx"
)

const (
	// batchSize caps rows per multi-row INSERT so bind parameters stay well
	// below PostgreSQL's 65,535 limit even on wide tables like match (~24 cols).
	batchSize = 500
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

// GetCityByID returns the city with the given ID, or an error wrapping
// football.ErrRecordNotFound when there is none.
func (p Postgres) GetCityByID(ctx context.Context, cityID uint) (football.City, error) {
	var m entity.City
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM city WHERE city_id = $1`, cityID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.City{}, fmt.Errorf("%w: city_id %d", football.ErrRecordNotFound, cityID)
		}

		return football.City{}, err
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

// GetStadiumByID returns the stadium with the given ID, enriched with
// stadium_metadata when present, or an error wrapping
// football.ErrRecordNotFound when there is none.
func (p Postgres) GetStadiumByID(ctx context.Context, stadiumID uint) (football.Stadium, error) {
	var m entity.Stadium
	if err := p.db.GetContext(ctx, &m, `
		SELECT s.stadium_id, s.name, s.city_id,
			sm.capacity, sm.opened_year, sm.latitude, sm.longitude, sm.photo_url,
			s.created_at, s.updated_at
		FROM stadium s
		LEFT JOIN stadium_metadata sm ON sm.stadium_id = s.stadium_id
		WHERE s.stadium_id = $1`, stadiumID); err != nil {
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

// ListStagesBySeasonID returns a season's stored stages in playing order.
func (p Postgres) ListStagesBySeasonID(ctx context.Context, seasonID uint) ([]football.Stage, error) {
	return p.listStages(ctx, seasonID)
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
// football.ErrRecordNotFound when the competition is unknown. Champion and
// hosts are the ones FIFA names for the season; a season FIFA names no winner
// for has no champion.
func (p Postgres) ListSeasons(ctx context.Context, competitionID uint) ([]football.SeasonSummary, error) {
	if _, err := p.GetCompetitionByID(ctx, competitionID); err != nil {
		return nil, err
	}

	var rows []entity.Season
	if err := p.db.SelectContext(ctx, &rows,
		`SELECT * FROM season WHERE competition_id = $1 ORDER BY start_date DESC, season_id DESC`, competitionID); err != nil {
		return nil, err
	}

	hosts, err := p.listSeasonHosts(ctx, competitionID)
	if err != nil {
		return nil, err
	}

	championIDs := make([]uint, 0, len(rows))
	for _, row := range rows {
		if id, ok := nullID(row.ChampionTeamID); ok {
			championIDs = append(championIDs, id)
		}
	}

	teams, err := p.teamsByID(ctx, championIDs)
	if err != nil {
		return nil, err
	}

	seasons := make([]football.SeasonSummary, len(rows))
	for i, row := range rows {
		seasons[i] = football.SeasonSummary{Season: row.ToDomain(), Hosts: hosts[row.SeasonID]}
		if seasons[i].Hosts == nil {
			seasons[i].Hosts = []football.Country{}
		}

		if id, ok := nullID(row.ChampionTeamID); ok {
			if team, ok := teams[id]; ok {
				seasons[i].Champion = &team
			}
		}
	}

	return seasons, nil
}

// GetSeasonOverview returns a season's stored FIFA statistics, the attendance
// its matches add up to and its stages in playing order, or an error wrapping
// football.ErrRecordNotFound when the season is unknown.
func (p Postgres) GetSeasonOverview(ctx context.Context, seasonID uint) (football.SeasonOverview, error) {
	season, err := p.GetSeasonByID(ctx, seasonID)
	if err != nil {
		return football.SeasonOverview{}, err
	}

	overview := football.SeasonOverview{Season: season}

	var stats entity.SeasonStats
	switch err := p.db.GetContext(ctx, &stats, `SELECT * FROM season_stats WHERE season_id = $1`, seasonID); {
	case err == nil:
		overview.Stats = new(stats.ToDomain())
	case !errors.Is(err, sql.ErrNoRows):
		return football.SeasonOverview{}, err
	}

	if err := p.db.GetContext(ctx, &overview.TotalAttendance,
		`SELECT coalesce(sum(attendance), 0) FROM match WHERE season_id = $1`, seasonID); err != nil {
		return football.SeasonOverview{}, err
	}

	stages, err := p.listStages(ctx, seasonID)
	if err != nil {
		return football.SeasonOverview{}, err
	}

	overview.Stages = stages

	return overview, nil
}

// ListTopScorers returns a season's scoring table by FIFA's rank, each line
// with its player and team. An unknown season, or one without the table
// stored, returns an empty slice.
func (p Postgres) ListTopScorers(ctx context.Context, seasonID uint) ([]football.TopScorerEntry, error) {
	var rows []entity.SeasonTopScorer
	if err := p.db.SelectContext(ctx, &rows,
		`SELECT * FROM season_top_scorer WHERE season_id = $1 ORDER BY rank, goals DESC, player_id`, seasonID); err != nil {
		return nil, err
	}

	playerIDs := make([]uint, len(rows))
	teamIDs := make([]uint, len(rows))

	for i, row := range rows {
		playerIDs[i] = row.PlayerID
		teamIDs[i] = row.TeamID
	}

	players, err := p.playersByID(ctx, playerIDs)
	if err != nil {
		return nil, err
	}

	teams, err := p.teamsByID(ctx, teamIDs)
	if err != nil {
		return nil, err
	}

	scorers := make([]football.TopScorerEntry, len(rows))
	for i, row := range rows {
		scorers[i] = football.TopScorerEntry{
			TopScorer: row.ToDomain(),
			Player:    players[row.PlayerID],
			Team:      teams[row.TeamID],
		}
	}

	return scorers, nil
}

// ListSeasonTeams returns the teams that played a season, ordered by group,
// position and name, each with its line in the stored group table when it has
// one. An unknown season returns an empty slice.
func (p Postgres) ListSeasonTeams(ctx context.Context, seasonID uint) ([]football.SeasonTeam, error) {
	var teamIDs []uint
	if err := p.db.SelectContext(ctx, &teamIDs, `
		SELECT home_team_id FROM match WHERE season_id = $1 AND home_team_id > 0
		UNION
		SELECT away_team_id FROM match WHERE season_id = $1 AND away_team_id > 0`, seasonID); err != nil {
		return nil, err
	}

	teams, err := p.teamsByID(ctx, teamIDs)
	if err != nil {
		return nil, err
	}

	var rows []entity.Standing
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT s.* FROM standing s
		JOIN stage st ON st.stage_id = s.stage_id
		WHERE s.season_id = $1
		ORDER BY st."order" DESC`, seasonID); err != nil {
		return nil, err
	}

	standings := make(map[uint]football.Standing, len(rows))
	for _, row := range rows {
		standings[row.TeamID] = row.ToDomain()
	}

	var championRow sql.NullInt64
	if err := p.db.GetContext(ctx, &championRow,
		`SELECT champion_team_id FROM season WHERE season_id = $1`, seasonID); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	championID, hasChampion := nullID(championRow)

	result := make([]football.SeasonTeam, 0, len(teams))

	for _, team := range teams {
		standing := standings[team.TeamID]
		result = append(result, football.SeasonTeam{
			Team:         team,
			GroupID:      standing.GroupID,
			Position:     standing.Position,
			Played:       standing.Played,
			Won:          standing.Won,
			Drawn:        standing.Drawn,
			Lost:         standing.Lost,
			GoalsFor:     standing.GoalsFor,
			GoalsAgainst: standing.GoalsAgainst,
			Points:       standing.Points,
			Champion:     hasChampion && championID == team.TeamID,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		a, b := result[i], result[j]

		switch {
		case (a.GroupID == nil) != (b.GroupID == nil):
			return a.GroupID != nil
		case a.GroupID != nil && *a.GroupID != *b.GroupID:
			return *a.GroupID < *b.GroupID
		case a.Position != b.Position:
			return a.Position < b.Position
		case a.Name != b.Name:
			return a.Name < b.Name
		default:
			return a.TeamID < b.TeamID
		}
	})

	return result, nil
}

// ListStadiumSummaries returns the stadiums a season played matches at, by
// name, with their curated metadata, city, country, number of matches and
// attendance. Matches without a stadium are left out. An unknown season
// returns an empty slice.
func (p Postgres) ListStadiumSummaries(ctx context.Context, seasonID uint) ([]football.StadiumSummary, error) {
	var rows []entity.StadiumSummary
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT s.stadium_id, s.name, s.city_id,
			sm.capacity, sm.opened_year, sm.latitude, sm.longitude, sm.photo_url,
			c.name AS city_name, co.country_code, co.name AS country_name,
			count(*) AS match_count, coalesce(sum(m.attendance), 0) AS total_attendance
		FROM match m
		JOIN stadium s ON s.stadium_id = m.stadium_id
		LEFT JOIN stadium_metadata sm ON sm.stadium_id = s.stadium_id
		LEFT JOIN city c ON c.city_id = s.city_id
		LEFT JOIN country co ON co.country_code = c.country_code
		WHERE m.season_id = $1 AND m.stadium_id <> 0
		GROUP BY s.stadium_id, s.name, s.city_id,
			sm.capacity, sm.opened_year, sm.latitude, sm.longitude, sm.photo_url,
			c.name, co.country_code, co.name
		ORDER BY s.name, s.stadium_id`, seasonID); err != nil {
		return nil, err
	}

	stadiums := make([]football.StadiumSummary, len(rows))
	for i, row := range rows {
		stadiums[i] = row.ToDomain()
	}

	return stadiums, nil
}

// ListGroupStandings returns the stored table of every group of a season, in
// stage and group order with each group's entries by position. A season with
// no stored table returns an empty slice.
func (p Postgres) ListGroupStandings(ctx context.Context, seasonID uint) ([]football.GroupStanding, error) {
	var rows []entity.Standing
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT s.* FROM standing s
		JOIN stage st ON st.stage_id = s.stage_id
		WHERE s.season_id = $1
		ORDER BY st."order", s.group_id NULLS FIRST, s.position, s.team_id`, seasonID); err != nil {
		return nil, err
	}

	groupByID, err := p.groupsBySeason(ctx, seasonID)
	if err != nil {
		return nil, err
	}

	teamIDs := make([]uint, len(rows))
	for i, row := range rows {
		teamIDs[i] = row.TeamID
	}

	teams, err := p.teamsByID(ctx, teamIDs)
	if err != nil {
		return nil, err
	}

	standings := make([]football.GroupStanding, 0)

	for _, row := range rows {
		entry := football.StandingEntry{Standing: row.ToDomain(), Team: teams[row.TeamID]}

		last := len(standings) - 1
		if last < 0 || !sameGroup(standings[last].Group, row) {
			var group football.Group
			if groupID, ok := nullID(row.GroupID); ok {
				group = groupByID[groupID]
			}

			standings = append(standings, football.GroupStanding{Group: group})
			last++
		}

		standings[last].Entries = append(standings[last].Entries, entry)
	}

	return standings, nil
}

// ListMatches returns a season's matches in kickoff order, each with its
// teams, stadium, stage and group, narrowed by the filter, or an error wrapping
// football.ErrRecordNotFound when the season is unknown. A season whose
// matches the filter excludes returns an empty slice.
func (p Postgres) ListMatches(ctx context.Context, filter football.MatchFilter) ([]football.MatchEntry, error) {
	if _, err := p.GetSeasonByID(ctx, filter.SeasonID); err != nil {
		return nil, err
	}

	var rows []entity.Match
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT * FROM match
		WHERE season_id = $1
		  AND ($2::bigint IS NULL OR stage_id = $2)
		  AND ($3::bigint IS NULL OR group_id = $3)
		  AND ($4::bigint IS NULL OR home_team_id = $4 OR away_team_id = $4)
		ORDER BY date, match_number, match_id`,
		filter.SeasonID, filter.StageID, filter.GroupID, filter.TeamID); err != nil {
		return nil, err
	}

	teamIDs := make([]uint, 0, 2*len(rows))
	stadiumIDs := make([]uint, 0, len(rows))

	for _, row := range rows {
		teamIDs = append(teamIDs, row.HomeTeamID, row.AwayTeamID)
		stadiumIDs = append(stadiumIDs, row.StadiumID)
	}

	teams, err := p.teamsByID(ctx, teamIDs)
	if err != nil {
		return nil, err
	}

	stadiums, err := p.stadiumsByID(ctx, stadiumIDs)
	if err != nil {
		return nil, err
	}

	stageList, err := p.listStages(ctx, filter.SeasonID)
	if err != nil {
		return nil, err
	}

	stages := make(map[uint]football.Stage, len(stageList))
	for _, stage := range stageList {
		stages[stage.StageID] = stage
	}

	groups, err := p.groupsBySeason(ctx, filter.SeasonID)
	if err != nil {
		return nil, err
	}

	entries := make([]football.MatchEntry, len(rows))

	for i, row := range rows {
		match := row.ToDomain()
		if stadium, ok := stadiums[row.StadiumID]; ok {
			match.Stadium = stadium
		}

		entries[i] = football.MatchEntry{
			Match: match,
			Home:  teams[row.HomeTeamID],
			Away:  teams[row.AwayTeamID],
			Stage: stages[row.StageID],
		}

		if groupID, ok := nullID(row.GroupID); ok {
			if group, ok := groups[groupID]; ok {
				entries[i].Group = &group
			}
		}
	}

	return entries, nil
}

// ListKnockoutStages returns a season's knockout stages in playing order, each
// with its matches by match number. A season with no knockout stage returns an
// empty slice.
func (p Postgres) ListKnockoutStages(ctx context.Context, seasonID uint) ([]football.KnockoutStage, error) {
	var stages []entity.Stage
	if err := p.db.SelectContext(ctx, &stages,
		`SELECT * FROM stage WHERE season_id = $1 AND type = $2 ORDER BY "order", stage_id`,
		seasonID, football.Knockout.String()); err != nil {
		return nil, err
	}

	var matches []entity.Match
	if err := p.db.SelectContext(ctx, &matches, `
		SELECT m.* FROM match m
		JOIN stage st ON st.stage_id = m.stage_id
		WHERE m.season_id = $1 AND st.type = $2
		ORDER BY m.match_number, m.date, m.match_id`, seasonID, football.Knockout.String()); err != nil {
		return nil, err
	}

	bracket := make([]football.KnockoutStage, len(stages))
	index := make(map[uint]int, len(stages))

	for i, stage := range stages {
		bracket[i] = football.KnockoutStage{Stage: stage.ToDomain(), Matches: []football.Match{}}
		index[stage.StageID] = i
	}

	for _, match := range matches {
		i := index[match.StageID]
		bracket[i].Matches = append(bracket[i].Matches, match.ToDomain())
	}

	return bracket, nil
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
// season, by jersey number and with the players' names, or an error wrapping
// football.ErrRecordNotFound when the team has no squad that season.
func (p Postgres) GetSquadByTeamAndSeasonID(ctx context.Context, teamID, seasonID uint) (football.Squad, error) {
	var rows []entity.SquadPlayer
	if err := p.db.SelectContext(ctx, &rows,
		`SELECT * FROM squad_player WHERE team_id = $1 AND season_id = $2 ORDER BY jersey_num NULLS LAST, player_id`,
		teamID, seasonID); err != nil {
		return football.Squad{}, err
	}

	if len(rows) == 0 {
		return football.Squad{}, fmt.Errorf("%w: team_id %d season_id %d", football.ErrRecordNotFound, teamID, seasonID)
	}

	season, err := p.GetSeasonByID(ctx, seasonID)
	if err != nil {
		return football.Squad{}, err
	}

	playerIDs := make([]uint, len(rows))
	for i, row := range rows {
		playerIDs[i] = row.PlayerID
	}

	players, err := p.playersByID(ctx, playerIDs)
	if err != nil {
		return football.Squad{}, err
	}

	squad := football.Squad{
		CompetitionID: season.CompetitionID,
		SeasonID:      seasonID,
		TeamID:        teamID,
		Players:       make([]football.SquadPlayer, len(rows)),
	}

	for i, row := range rows {
		squad.Players[i] = row.ToDomain()
		if player, ok := players[row.PlayerID]; ok {
			squad.Players[i].Player = player
		}
	}

	return squad, nil
}

// HasMatchDetails reports whether match details (at least one team-sheet
// player) are already stored for the given match.
func (p Postgres) HasMatchDetails(ctx context.Context, matchID uint) (bool, error) {
	var exists bool
	if err := p.db.GetContext(ctx, &exists, `SELECT EXISTS(SELECT 1 FROM match_player WHERE match_id = $1)`, matchID); err != nil {
		return false, err
	}

	return exists, nil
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

// SaveMatch stores the match; a row that already exists is updated so
// scheduled matches pick up scores, attendance and status on re-runs.
func (p Postgres) SaveMatch(ctx context.Context, match football.Match) error {
	return p.SaveMatches(ctx, []football.Match{match})
}

// SaveMatches stores matches in a single transaction; rows that already exist
// are updated.
func (p Postgres) SaveMatches(ctx context.Context, matches []football.Match) error {
	if len(matches) == 0 {
		return nil
	}

	rows := dedupeByKey(matches, func(m football.Match) uint { return m.MatchID }, entity.NewMatch)

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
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
				:match_status, :result_type, :match_number, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
			)
			ON CONFLICT (match_id) DO UPDATE SET
				competition_id = EXCLUDED.competition_id, season_id = EXCLUDED.season_id,
				stage_id = EXCLUDED.stage_id, group_id = EXCLUDED.group_id,
				attendance = EXCLUDED.attendance, date = EXCLUDED.date, local_date = EXCLUDED.local_date,
				home_team_id = EXCLUDED.home_team_id, home_team_tactics = EXCLUDED.home_team_tactics,
				away_team_id = EXCLUDED.away_team_id, away_team_tactics = EXCLUDED.away_team_tactics,
				regular_score_home = EXCLUDED.regular_score_home, regular_score_away = EXCLUDED.regular_score_away,
				penalty_shootout_score_home = EXCLUDED.penalty_shootout_score_home,
				penalty_shootout_score_away = EXCLUDED.penalty_shootout_score_away,
				stadium_id = EXCLUDED.stadium_id, match_time = EXCLUDED.match_time,
				winner_id = EXCLUDED.winner_id, place_holder_home = EXCLUDED.place_holder_home,
				place_holder_away = EXCLUDED.place_holder_away, match_status = EXCLUDED.match_status,
				result_type = EXCLUDED.result_type, match_number = EXCLUDED.match_number,
				updated_at = CURRENT_TIMESTAMP`, rows)
	})
}

// SaveMatchDetails stores the team sheets of both teams of a match atomically
// in a single transaction so a partial failure never leaves a match half-saved.
func (p Postgres) SaveMatchDetails(ctx context.Context, details football.MatchDetails) error {
	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		if err := p.saveTeamSheetTx(ctx, tx, details.MatchKey, details.HomeTeam); err != nil {
			return err
		}

		return p.saveTeamSheetTx(ctx, tx, details.MatchKey, details.AwayTeam)
	})
}

// SaveMatchTimeline stores the penalties and assists of a match timeline in a
// single transaction; rows already stored are updated.
func (p Postgres) SaveMatchTimeline(ctx context.Context, timeline football.MatchTimeline) error {
	if len(timeline.Penalties) == 0 && len(timeline.Assists) == 0 {
		return nil
	}

	penalties := dedupeByKey(timeline.Penalties, func(mp football.MatchPenalty) uint { return mp.EventID },
		func(mp football.MatchPenalty) entity.MatchPenalty {
			return entity.NewMatchPenalty(timeline.MatchKey, mp)
		})
	assists := dedupeByKey(timeline.Assists, func(ma football.MatchAssist) uint { return ma.EventID },
		func(ma football.MatchAssist) entity.MatchAssist { return entity.NewMatchAssist(timeline.MatchKey, ma) })

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		if err := p.saveMatchPenalties(ctx, tx, penalties); err != nil {
			return err
		}

		return p.saveMatchAssists(ctx, tx, assists)
	})
}

// SaveCountries stores countries in a single transaction; rows that already
// exist are left untouched.
func (p Postgres) SaveCountries(ctx context.Context, countries []football.Country) error {
	if len(countries) == 0 {
		return nil
	}

	rows := make([]entity.Country, len(countries))
	for i, c := range countries {
		rows[i] = entity.NewCountry(c)
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO country (country_code, name, alias, iso2_code, iso3_code, created_at, updated_at)
			VALUES (:country_code, :name, :alias, :iso2_code, :iso3_code, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (country_code) DO NOTHING`, rows)
	})
}

// SaveConfederations stores confederations in a single transaction; rows that
// already exist are left untouched.
func (p Postgres) SaveConfederations(ctx context.Context, confederations []football.Confederation) error {
	if len(confederations) == 0 {
		return nil
	}

	rows := make([]entity.Confederation, len(confederations))
	for i, c := range confederations {
		rows[i] = entity.NewConfederation(c)
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO confederation (confederation_code, name, acronym, country_code, created_at, updated_at)
			VALUES (:confederation_code, :name, :acronym, :country_code, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (confederation_code) DO NOTHING`, rows)
	})
}

// SaveStages stores stages in a single transaction; rows that already exist
// are left untouched.
func (p Postgres) SaveStages(ctx context.Context, stages []football.Stage) error {
	if len(stages) == 0 {
		return nil
	}

	rows := make([]entity.Stage, len(stages))
	for i, s := range stages {
		rows[i] = entity.NewStage(s)
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO stage (stage_id, season_id, competition_id, name, start_date, end_date, type, "order", created_at, updated_at)
			VALUES (:stage_id, :season_id, :competition_id, :name, :start_date, :end_date, :type, :order, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (stage_id) DO NOTHING`, rows)
	})
}

// SaveGroups stores groups in a single transaction; rows that already exist
// are left untouched.
func (p Postgres) SaveGroups(ctx context.Context, groups []football.Group) error {
	if len(groups) == 0 {
		return nil
	}

	rows := make([]entity.Group, len(groups))
	for i, g := range groups {
		rows[i] = entity.NewGroup(g)
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO "group" (group_id, season_id, competition_id, stage_id, name, start_date, end_date, "order", created_at, updated_at)
			VALUES (:group_id, :season_id, :competition_id, :stage_id, :name, :start_date, :end_date, :order, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (group_id) DO NOTHING`, rows)
	})
}

// SaveStadiums stores stadiums in a single transaction; rows that already
// exist are left untouched.
func (p Postgres) SaveStadiums(ctx context.Context, stadiums []football.Stadium) error {
	if len(stadiums) == 0 {
		return nil
	}

	rows := make([]entity.Stadium, len(stadiums))
	for i, s := range stadiums {
		rows[i] = entity.NewStadium(s)
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO stadium (stadium_id, name, city_id, created_at, updated_at)
			VALUES (:stadium_id, :name, :city_id, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (stadium_id) DO NOTHING`, rows)
	})
}

// SavePlayers stores players in a single transaction; rows that already exist
// are left untouched.
func (p Postgres) SavePlayers(ctx context.Context, players []football.Player) error {
	if len(players) == 0 {
		return nil
	}

	rows := make([]entity.Player, len(players))
	for i, pl := range players {
		rows[i] = entity.NewPlayer(pl)
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO player (player_id, name, short_name, birth_date, weight, height, created_at, updated_at)
			VALUES (:player_id, :name, :short_name, :birth_date, :weight, :height, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (player_id) DO NOTHING`, rows)
	})
}

// SaveSquadPlayers stores squad entries in a single transaction; rows that
// already exist are left untouched.
func (p Postgres) SaveSquadPlayers(ctx context.Context, squadPlayers []football.SquadPlayer) error {
	if len(squadPlayers) == 0 {
		return nil
	}

	rows := make([]entity.SquadPlayer, len(squadPlayers))
	for i, sp := range squadPlayers {
		rows[i] = entity.NewSquadPlayer(sp)
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO squad_player (team_id, player_id, season_id, jersey_num, "position")
			VALUES (:team_id, :player_id, :season_id, :jersey_num, :position)
			ON CONFLICT (team_id, player_id, season_id) DO NOTHING`, rows)
	})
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
		INSERT INTO season (season_id, competition_id, name, abbreviation, start_date, end_date, created_at, updated_at)
		VALUES (:season_id, :competition_id, :name, :abbreviation, :start_date, :end_date, now(), now())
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

// SaveSeasonChampion records the team that won the season.
func (p Postgres) SaveSeasonChampion(ctx context.Context, seasonID, teamID uint) error {
	_, err := p.db.ExecContext(ctx,
		`UPDATE season SET champion_team_id = $2, updated_at = now() WHERE season_id = $1`, seasonID, teamID)

	return err
}

// SaveSeasonHostTeams stores the teams hosting the season in a single
// transaction; rows already stored are left untouched.
func (p Postgres) SaveSeasonHostTeams(ctx context.Context, seasonID uint, teamIDs []uint) error {
	if len(teamIDs) == 0 {
		return nil
	}

	rows := make([]entity.SeasonHostTeam, len(teamIDs))
	for i, teamID := range teamIDs {
		rows[i] = entity.SeasonHostTeam{SeasonID: seasonID, TeamID: teamID}
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO season_host_team (season_id, team_id)
			VALUES (:season_id, :team_id)
			ON CONFLICT (season_id, team_id) DO NOTHING`, rows)
	})
}

// SaveSeasonStats stores FIFA's statistics of a season; a row already stored is
// updated.
func (p Postgres) SaveSeasonStats(ctx context.Context, stats football.SeasonStats) error {
	m := entity.NewSeasonStats(stats)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO season_stats (
			season_id, avg_attendance, avg_total_attempts, goals_per_match, goals_scored, matches_played,
			qualified_teams, red_cards_per_match, yellow_cards_per_match, start_date, end_date
		) VALUES (
			:season_id, :avg_attendance, :avg_total_attempts, :goals_per_match, :goals_scored, :matches_played,
			:qualified_teams, :red_cards_per_match, :yellow_cards_per_match, :start_date, :end_date
		)
		ON CONFLICT (season_id) DO UPDATE SET
			avg_attendance = EXCLUDED.avg_attendance, avg_total_attempts = EXCLUDED.avg_total_attempts,
			goals_per_match = EXCLUDED.goals_per_match, goals_scored = EXCLUDED.goals_scored,
			matches_played = EXCLUDED.matches_played, qualified_teams = EXCLUDED.qualified_teams,
			red_cards_per_match = EXCLUDED.red_cards_per_match,
			yellow_cards_per_match = EXCLUDED.yellow_cards_per_match,
			start_date = EXCLUDED.start_date, end_date = EXCLUDED.end_date`, m)

	return err
}

// SaveStandings stores the lines of a stage's table in a single transaction;
// rows already stored are updated.
func (p Postgres) SaveStandings(ctx context.Context, standings []football.Standing) error {
	if len(standings) == 0 {
		return nil
	}

	type standingKey struct {
		stageID uint
		teamID  uint
	}

	rows := dedupeByKey(standings, func(s football.Standing) standingKey {
		return standingKey{stageID: s.StageID, teamID: s.TeamID}
	}, entity.NewStanding)

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO standing (
				season_id, competition_id, stage_id, group_id, team_id, "position", played, won, drawn, lost,
				goals_for, goals_against, goal_difference, points, qualification_status,
				fair_play_coefficient, team_conduct_score
			) VALUES (
				:season_id, :competition_id, :stage_id, :group_id, :team_id, :position, :played, :won, :drawn, :lost,
				:goals_for, :goals_against, :goal_difference, :points, :qualification_status,
				:fair_play_coefficient, :team_conduct_score
			)
			ON CONFLICT (stage_id, team_id) DO UPDATE SET
				season_id = EXCLUDED.season_id, competition_id = EXCLUDED.competition_id,
				group_id = EXCLUDED.group_id, "position" = EXCLUDED."position", played = EXCLUDED.played,
				won = EXCLUDED.won, drawn = EXCLUDED.drawn, lost = EXCLUDED.lost,
				goals_for = EXCLUDED.goals_for, goals_against = EXCLUDED.goals_against,
				goal_difference = EXCLUDED.goal_difference, points = EXCLUDED.points,
				qualification_status = EXCLUDED.qualification_status,
				fair_play_coefficient = EXCLUDED.fair_play_coefficient,
				team_conduct_score = EXCLUDED.team_conduct_score`, rows)
	})
}

// SaveTopScorers stores a season's scoring table in a single transaction; rows
// already stored are updated.
func (p Postgres) SaveTopScorers(ctx context.Context, scorers []football.TopScorer) error {
	if len(scorers) == 0 {
		return nil
	}

	type topScorerKey struct {
		seasonID uint
		playerID uint
	}

	rows := dedupeByKey(scorers, func(s football.TopScorer) topScorerKey {
		return topScorerKey{seasonID: s.SeasonID, playerID: s.PlayerID}
	}, entity.NewSeasonTopScorer)

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO season_top_scorer (
				season_id, player_id, team_id, rank, matches_played, minutes_played, goals, assists,
				penalty_goals, attempts, attempts_on_target
			) VALUES (
				:season_id, :player_id, :team_id, :rank, :matches_played, :minutes_played, :goals, :assists,
				:penalty_goals, :attempts, :attempts_on_target
			)
			ON CONFLICT (season_id, player_id) DO UPDATE SET
				team_id = EXCLUDED.team_id, rank = EXCLUDED.rank, matches_played = EXCLUDED.matches_played,
				minutes_played = EXCLUDED.minutes_played, goals = EXCLUDED.goals, assists = EXCLUDED.assists,
				penalty_goals = EXCLUDED.penalty_goals, attempts = EXCLUDED.attempts,
				attempts_on_target = EXCLUDED.attempts_on_target`, rows)
	})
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

func (p Postgres) withTx(ctx context.Context, fn func(tx *sqlx.Tx) error) error {
	tx, err := p.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}

	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}

	return tx.Commit()
}

func (p Postgres) saveTeamSheetTx(ctx context.Context, tx *sqlx.Tx, mk football.MatchKey, team football.TeamSheet) error {
	key := entity.NewMatchDetailsKey(mk, team.TeamID)

	players := make([]entity.MatchPlayer, len(team.Players))
	for i, player := range team.Players {
		players[i] = entity.NewMatchPlayer(key, player)
	}

	if err := p.saveMatchPlayers(ctx, tx, players); err != nil {
		return err
	}

	goals := make([]entity.MatchGoal, len(team.Goals))
	for i, goal := range team.Goals {
		goals[i] = entity.NewMatchGoal(key, goal)
	}

	if err := p.saveMatchGoals(ctx, tx, goals); err != nil {
		return err
	}

	bookings := make([]entity.MatchBooking, 0, len(team.Bookings))
	for _, b := range team.Bookings {
		if b.PlayerID == nil {
			continue
		}

		bookings = append(bookings, entity.NewMatchBooking(key, b))
	}

	if err := p.saveMatchBookings(ctx, tx, bookings); err != nil {
		return err
	}

	substitutions := make([]entity.MatchSubstitution, len(team.Substitutions))
	for i, s := range team.Substitutions {
		substitutions[i] = entity.NewMatchSubstitution(key, s)
	}

	return p.saveMatchSubstitutions(ctx, tx, substitutions)
}

func (p Postgres) saveMatchPlayers(ctx context.Context, tx *sqlx.Tx, rows []entity.MatchPlayer) error {
	return execBatch(ctx, tx, `
		INSERT INTO match_player (
			match_id, competition_id, season_id, stage_id, group_id, team_id, sequence,
			player_id, shirt_number, status, captain, "position", field_status, lineup_x, lineup_y
		) VALUES (
			:match_id, :competition_id, :season_id, :stage_id, :group_id, :team_id, :sequence,
			:player_id, :shirt_number, :status, :captain, :position, :field_status, :lineup_x, :lineup_y
		)
		ON CONFLICT (match_id, team_id, sequence, player_id) DO UPDATE SET
			competition_id = EXCLUDED.competition_id, season_id = EXCLUDED.season_id,
			stage_id = EXCLUDED.stage_id, group_id = EXCLUDED.group_id,
			shirt_number = EXCLUDED.shirt_number, status = EXCLUDED.status,
			captain = EXCLUDED.captain, "position" = EXCLUDED."position",
			field_status = EXCLUDED.field_status,
			lineup_x = EXCLUDED.lineup_x, lineup_y = EXCLUDED.lineup_y`, rows)
}

func (p Postgres) saveMatchGoals(ctx context.Context, tx *sqlx.Tx, rows []entity.MatchGoal) error {
	return execBatch(ctx, tx, `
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
			minute = EXCLUDED.minute, period = EXCLUDED.period`, rows)
}

func (p Postgres) saveMatchBookings(ctx context.Context, tx *sqlx.Tx, rows []entity.MatchBooking) error {
	return execBatch(ctx, tx, `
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
			minute = EXCLUDED.minute, period = EXCLUDED.period`, rows)
}

func (p Postgres) saveMatchSubstitutions(ctx context.Context, tx *sqlx.Tx, rows []entity.MatchSubstitution) error {
	return execBatch(ctx, tx, `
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
			substitute_position = EXCLUDED.substitute_position`, rows)
}

func (p Postgres) saveMatchPenalties(ctx context.Context, tx *sqlx.Tx, rows []entity.MatchPenalty) error {
	return execBatch(ctx, tx, `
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
			shootout_score_away = EXCLUDED.shootout_score_away`, rows)
}

func (p Postgres) saveMatchAssists(ctx context.Context, tx *sqlx.Tx, rows []entity.MatchAssist) error {
	return execBatch(ctx, tx, `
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
			minute = EXCLUDED.minute, period = EXCLUDED.period`, rows)
}

// listSeasonHosts returns, by season ID, the countries of the teams hosting
// each season of the competition.
func (p Postgres) listSeasonHosts(ctx context.Context, competitionID uint) (map[uint][]football.Country, error) {
	var rows []entity.SeasonHostTeam
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT h.* FROM season_host_team h
		JOIN season s ON s.season_id = h.season_id
		WHERE s.competition_id = $1
		ORDER BY h.season_id, h.team_id`, competitionID); err != nil {
		return nil, err
	}

	teamIDs := make([]uint, len(rows))
	for i, row := range rows {
		teamIDs[i] = row.TeamID
	}

	teams, err := p.teamsByID(ctx, teamIDs)
	if err != nil {
		return nil, err
	}

	codes := make([]string, 0, len(teams))
	for _, team := range teams {
		codes = append(codes, team.CountryCode)
	}

	countries, err := p.countriesByCode(ctx, codes)
	if err != nil {
		return nil, err
	}

	hosts := make(map[uint][]football.Country)
	for _, row := range rows {
		if country, ok := countries[teams[row.TeamID].CountryCode]; ok {
			hosts[row.SeasonID] = append(hosts[row.SeasonID], country)
		}
	}

	return hosts, nil
}

// listStages returns a season's stages in playing order.
func (p Postgres) listStages(ctx context.Context, seasonID uint) ([]football.Stage, error) {
	var rows []entity.Stage
	if err := p.db.SelectContext(ctx, &rows, `SELECT * FROM stage WHERE season_id = $1 ORDER BY "order", stage_id`, seasonID); err != nil {
		return nil, err
	}

	stages := make([]football.Stage, len(rows))
	for i, row := range rows {
		stages[i] = row.ToDomain()
	}

	return stages, nil
}

// teamsByID returns the stored teams among ids, by ID. An ID with no team is
// absent from the result.
func (p Postgres) teamsByID(ctx context.Context, ids []uint) (map[uint]football.Team, error) {
	teams := make(map[uint]football.Team, len(ids))
	if len(ids) == 0 {
		return teams, nil
	}

	query, args, err := sqlx.In(`SELECT * FROM team WHERE team_id IN (?)`, ids)
	if err != nil {
		return nil, err
	}

	var rows []entity.Team
	if err := p.db.SelectContext(ctx, &rows, p.db.Rebind(query), args...); err != nil {
		return nil, err
	}

	for _, row := range rows {
		teams[row.TeamID] = row.ToDomain()
	}

	return teams, nil
}

// stadiumsByID returns the stored stadiums among ids, by ID, enriched with
// stadium_metadata when present. An ID with no stadium is absent from the
// result.
func (p Postgres) stadiumsByID(ctx context.Context, ids []uint) (map[uint]football.Stadium, error) {
	stadiums := make(map[uint]football.Stadium, len(ids))
	if len(ids) == 0 {
		return stadiums, nil
	}

	query, args, err := sqlx.In(`
		SELECT s.stadium_id, s.name, s.city_id,
			sm.capacity, sm.opened_year, sm.latitude, sm.longitude, sm.photo_url,
			s.created_at, s.updated_at
		FROM stadium s
		LEFT JOIN stadium_metadata sm ON sm.stadium_id = s.stadium_id
		WHERE s.stadium_id IN (?)`, ids)
	if err != nil {
		return nil, err
	}

	var rows []entity.Stadium
	if err := p.db.SelectContext(ctx, &rows, p.db.Rebind(query), args...); err != nil {
		return nil, err
	}

	for _, row := range rows {
		stadiums[row.StadiumID] = row.ToDomain()
	}

	return stadiums, nil
}

// groupsBySeason returns a season's groups, by ID.
func (p Postgres) groupsBySeason(ctx context.Context, seasonID uint) (map[uint]football.Group, error) {
	var rows []entity.Group
	if err := p.db.SelectContext(ctx, &rows, `SELECT * FROM "group" WHERE season_id = $1`, seasonID); err != nil {
		return nil, err
	}

	groups := make(map[uint]football.Group, len(rows))
	for _, row := range rows {
		groups[row.GroupID] = row.ToDomain()
	}

	return groups, nil
}

// playersByID returns the stored players among ids, by ID. An ID with no
// player is absent from the result.
func (p Postgres) playersByID(ctx context.Context, ids []uint) (map[uint]football.Player, error) {
	players := make(map[uint]football.Player, len(ids))
	if len(ids) == 0 {
		return players, nil
	}

	query, args, err := sqlx.In(`SELECT * FROM player WHERE player_id IN (?)`, ids)
	if err != nil {
		return nil, err
	}

	var rows []entity.Player
	if err := p.db.SelectContext(ctx, &rows, p.db.Rebind(query), args...); err != nil {
		return nil, err
	}

	for _, row := range rows {
		players[row.PlayerID] = row.ToDomain()
	}

	return players, nil
}

// countriesByCode returns the stored countries among codes, by code. A code
// with no country is absent from the result.
func (p Postgres) countriesByCode(ctx context.Context, codes []string) (map[string]football.Country, error) {
	countries := make(map[string]football.Country, len(codes))
	if len(codes) == 0 {
		return countries, nil
	}

	query, args, err := sqlx.In(`SELECT * FROM country WHERE country_code IN (?)`, codes)
	if err != nil {
		return nil, err
	}

	var rows []entity.Country
	if err := p.db.SelectContext(ctx, &rows, p.db.Rebind(query), args...); err != nil {
		return nil, err
	}

	for _, row := range rows {
		countries[row.CountryCode] = row.ToDomain()
	}

	return countries, nil
}

// nullID extracts a non-negative uint from a nullable bigint column.
func nullID(v sql.NullInt64) (uint, bool) {
	if !v.Valid || v.Int64 < 0 {
		return 0, false
	}

	return uint(v.Int64), true
}

// sameGroup reports whether a standing row belongs to the group already
// started in the result: both without a group, or the same group.
func sameGroup(group football.Group, row entity.Standing) bool {
	groupID, ok := nullID(row.GroupID)
	if !ok {
		return group.GroupID == 0
	}

	return group.GroupID == groupID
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

// execBatch runs a multi-row NamedExecContext in chunks of batchSize.
func execBatch[T any](ctx context.Context, tx *sqlx.Tx, query string, rows []T) error {
	for start := 0; start < len(rows); start += batchSize {
		end := min(start+batchSize, len(rows))
		if _, err := tx.NamedExecContext(ctx, query, rows[start:end]); err != nil {
			return err
		}
	}

	return nil
}

// dedupeByKey maps items into database rows, keeping the last item per key so
// PostgreSQL ON CONFLICT DO UPDATE never sees duplicate primary keys within a
// single multi-row INSERT statement.
func dedupeByKey[In, Out any, K comparable](items []In, keyFn func(In) K, mapFn func(In) Out) []Out {
	index := make(map[K]int, len(items))
	rows := make([]Out, 0, len(items))

	for _, item := range items {
		k := keyFn(item)
		if idx, exists := index[k]; exists {
			rows[idx] = mapFn(item)
			continue
		}

		index[k] = len(rows)
		rows = append(rows, mapFn(item))
	}

	return rows
}
