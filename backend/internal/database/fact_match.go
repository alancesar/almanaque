package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"almanaque/internal/database/entity"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

// GetMatchByID returns the match with the given ID, its stadium filled in with
// name, city, country and metadata when stored, or an error wrapping
// apperr.ErrRecordNotFound when there is none. A stadium that is missing
// leaves only its ID.
func (p Postgres) GetMatchByID(ctx context.Context, matchID uint) (football.Match, error) {
	var m entity.Match
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM match WHERE match_id = $1`, matchID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Match{}, fmt.Errorf("%w: match_id %d", apperr.ErrRecordNotFound, matchID)
		}

		return football.Match{}, err
	}

	match := m.ToDomain()

	stadiums, err := p.stadiumsByID(ctx, []uint{m.StadiumID})
	if err != nil {
		return football.Match{}, err
	}

	if stadium, ok := stadiums[m.StadiumID]; ok {
		match.Stadium = stadium
	}

	return match, nil
}

// ListMatches returns a season's matches in kickoff order, each with its
// teams, stadium, stage and group, narrowed by the filter (all statuses unless it names one), or an error wrapping
// apperr.ErrRecordNotFound when the season is unknown. A season whose
// matches the filter excludes returns an empty slice.
func (p Postgres) ListMatches(ctx context.Context, filter football.MatchFilter) ([]football.MatchEntry, error) {
	if _, err := p.GetSeasonByID(ctx, filter.SeasonID); err != nil {
		return nil, err
	}

	var statusFilter string
	if filter.Status != nil {
		statusFilter = filter.Status.String()
	}

	var rows []entity.Match
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT * FROM match
		WHERE season_id = $1
		  AND ($2::bigint IS NULL OR stage_id = $2)
		  AND ($3::bigint IS NULL OR group_id = $3)
		  AND ($4::bigint IS NULL OR home_team_id = $4 OR away_team_id = $4)
		  AND ($5 = '' OR match_status = $5)
		ORDER BY date, match_number, match_id`,
		filter.SeasonID, filter.StageID, filter.GroupID, filter.TeamID, statusFilter); err != nil {
		return nil, err
	}

	teamIDs := make([]uint, 0, 2*len(rows))
	stadiumIDs := make([]uint, 0, len(rows))

	for _, row := range rows {
		homeID, _ := nullID(row.HomeTeamID)
		awayID, _ := nullID(row.AwayTeamID)

		teamIDs = append(teamIDs, homeID, awayID)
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
			Home:  teams[match.HomeTeam.TeamID],
			Away:  teams[match.AwayTeam.TeamID],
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

// ListHeadToHeadMatches returns every played match between teamA and teamB, or
// teams they inherited (team_heir), newest first, enriched with competition, season, stage, stadium and team
// names. Optional competitionID, gender (Male or Female) and known ageType
// narrow the query.
func (p Postgres) ListHeadToHeadMatches(
	ctx context.Context,
	teamAID, teamBID uint,
	competitionID *uint,
	gender football.Gender,
	ageType football.AgeType,
) ([]football.HeadToHeadMatch, error) {
	var genderFilter string
	if gender == football.Male || gender == football.Female {
		genderFilter = gender.String()
	}

	var ageTypeFilter string
	if ageType.IsKnown() {
		ageTypeFilter = ageType.String()
	}

	var rows []entity.HeadToHeadMatch
	if err := p.db.SelectContext(ctx, &rows, `
		WITH side_a AS (
			SELECT $1::bigint AS team_id UNION SELECT team_id FROM team_heir WHERE heir_team_id = $1
		), side_b AS (
			SELECT $2::bigint AS team_id UNION SELECT team_id FROM team_heir WHERE heir_team_id = $2
		)
		SELECT m.*,
			c.name AS competition_name,
			s.name AS season_name,
			st.name AS stage_name,
			sd.name AS stadium_name,
			ht.name AS home_team_name,
			at.name AS away_team_name,
			ht.country_code AS home_country_code,
			at.country_code AS away_country_code
		FROM match m
		JOIN competition c ON c.competition_id = m.competition_id
		JOIN season s ON s.season_id = m.season_id
		JOIN stage st ON st.stage_id = m.stage_id
		JOIN stadium sd ON sd.stadium_id = m.stadium_id
		JOIN team ht ON ht.team_id = m.home_team_id
		JOIN team at ON at.team_id = m.away_team_id
		WHERE ((m.home_team_id IN (SELECT team_id FROM side_a) AND m.away_team_id IN (SELECT team_id FROM side_b))
		    OR (m.home_team_id IN (SELECT team_id FROM side_b) AND m.away_team_id IN (SELECT team_id FROM side_a)))
		  AND m.match_status = $3
		  AND ($4::bigint IS NULL OR m.competition_id = $4)
		  AND ($5 = '' OR c.gender = $5)
		  AND ($6 = '' OR c.age_type = $6 OR c.age_type IN ('', 'Unknown'))
		ORDER BY m.date DESC, m.match_number DESC, m.match_id DESC`,
		teamAID, teamBID, football.MatchStatusPlayed.String(), competitionID, genderFilter, ageTypeFilter); err != nil {
		return nil, err
	}

	matches := make([]football.HeadToHeadMatch, len(rows))
	for i, row := range rows {
		matches[i] = row.ToDomain()
	}

	return matches, nil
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
				match_status, result_type, match_number, ifes_id, home_possession, away_possession,
				created_at, updated_at
			) VALUES (
				:match_id, :competition_id, :season_id, :stage_id, :group_id, :attendance, :date, :local_date,
				:home_team_id, :home_team_tactics, :away_team_id, :away_team_tactics,
				:regular_score_home, :regular_score_away, :penalty_shootout_score_home, :penalty_shootout_score_away,
				:stadium_id, :match_time, :winner_id, :place_holder_home, :place_holder_away,
				:match_status, :result_type, :match_number, :ifes_id, :home_possession, :away_possession,
				CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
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
				ifes_id = EXCLUDED.ifes_id,
				-- a null from FIFA never erases a stored possession
				home_possession = COALESCE(EXCLUDED.home_possession, match.home_possession),
				away_possession = COALESCE(EXCLUDED.away_possession, match.away_possession),
				updated_at = CURRENT_TIMESTAMP`, rows)
	})
}

// ListTeamMatchResults returns every played match of the competition once per
// team that played it, with the stage and the score from that team's side.
func (p Postgres) ListTeamMatchResults(ctx context.Context, competitionID uint) ([]football.TeamMatchResult, error) {
	var rows []entity.TeamMatchResult
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT t.*, m.season_id, st.name AS stage_name, st."order" AS stage_order,
			m.regular_score_home AS goals_for,
			m.regular_score_away AS goals_against,
			COALESCE(m.winner_id = m.home_team_id AND m.penalty_shootout_score_home IS NOT NULL, false) AS shootout_won
		FROM match m
		JOIN stage st ON st.stage_id = m.stage_id
		JOIN team t ON t.team_id = m.home_team_id
		WHERE m.competition_id = $1 AND m.match_status = $2
		UNION ALL
		SELECT t.*, m.season_id, st.name, st."order",
			m.regular_score_away,
			m.regular_score_home,
			COALESCE(m.winner_id = m.away_team_id AND m.penalty_shootout_score_away IS NOT NULL, false)
		FROM match m
		JOIN stage st ON st.stage_id = m.stage_id
		JOIN team t ON t.team_id = m.away_team_id
		WHERE m.competition_id = $1 AND m.match_status = $2
		ORDER BY season_id, stage_order`,
		competitionID, football.MatchStatusPlayed.String()); err != nil {
		return nil, err
	}

	results := make([]football.TeamMatchResult, len(rows))
	for i, row := range rows {
		results[i] = row.ToDomain()
	}

	return results, nil
}
