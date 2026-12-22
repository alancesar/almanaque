package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"almanaque/internal/database/entity"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

// GetCompetitionByID returns the competition with the given ID, or an error
// wrapping apperr.ErrRecordNotFound when there is none.
func (p Postgres) GetCompetitionByID(ctx context.Context, competitionID uint) (football.Competition, error) {
	var m entity.Competition
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM competition WHERE competition_id = $1`, competitionID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Competition{}, fmt.Errorf("%w: competition_id %d", apperr.ErrRecordNotFound, competitionID)
		}

		return football.Competition{}, err
	}

	return m.ToDomain(), nil
}

// SaveCompetition stores the competition; a row that already exists is left
// untouched.
func (p Postgres) SaveCompetition(ctx context.Context, competition football.Competition) error {
	m := entity.NewCompetition(competition)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO competition (competition_id, name, gender, age_type, created_at, updated_at)
		VALUES (:competition_id, :name, :gender, :age_type, now(), now())
		ON CONFLICT (competition_id) DO NOTHING`, m)

	return err
}

// ListCompetitions returns every competition, ordered by name, with its
// number of seasons, matches and goals. Goals are those on a scoreboard, own
// goals included; penalty shootout kicks are left out. With no competitions
// stored it returns an empty slice.
func (p Postgres) ListCompetitions(ctx context.Context) ([]football.CompetitionSummary, error) {
	var rows []entity.CompetitionSummary
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT c.competition_id, c.name, c.gender, c.age_type,
			(SELECT count(*) FROM season s WHERE s.competition_id = c.competition_id) AS season_count,
			(SELECT count(*) FROM match m WHERE m.competition_id = c.competition_id AND m.match_status = $2) AS match_count,
			(SELECT count(*) FROM match_goal g
				WHERE g.competition_id = c.competition_id
				AND g.period IS DISTINCT FROM $1) AS goal_count
		FROM competition c
		ORDER BY c.name, c.competition_id`, football.PenaltyShootout.String(), football.MatchStatusPlayed.String()); err != nil {
		return nil, err
	}

	competitions := make([]football.CompetitionSummary, len(rows))
	for i, row := range rows {
		competitions[i] = row.ToDomain()
	}

	return competitions, nil
}

// GetSeasonByID returns the season with the given ID, or an error wrapping
// apperr.ErrRecordNotFound when there is none.
func (p Postgres) GetSeasonByID(ctx context.Context, seasonID uint) (football.Season, error) {
	var m entity.Season
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM season WHERE season_id = $1`, seasonID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Season{}, fmt.Errorf("%w: season_id %d", apperr.ErrRecordNotFound, seasonID)
		}

		return football.Season{}, err
	}

	return m.ToDomain(), nil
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

// SaveSeasonChampion records the team that won the season.
func (p Postgres) SaveSeasonChampion(ctx context.Context, seasonID, teamID uint) error {
	_, err := p.db.ExecContext(ctx,
		`UPDATE season SET champion_team_id = $2, updated_at = now() WHERE season_id = $1`, seasonID, teamID)

	return err
}

// ListSeasons returns the seasons of a competition, newest first, each with
// its champion and host countries, or an error wrapping
// apperr.ErrRecordNotFound when the competition is unknown. Champion and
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
		seasons[i].Upcoming = seasons[i].StartDate.After(time.Now())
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

// ListSeasonRunnersUp maps a season ID to its runner-up, for the editions
// decided without a final match (the 1950 World Cup): no "Final" stage, a
// last stage of type League with every match played, and the runner-up is the
// second of its table. Any other edition is absent from the map, its
// runner-up being the loser of the final. It pairs with deriveSeasonChampion,
// which takes the first of the same table.
func (p Postgres) ListSeasonRunnersUp(ctx context.Context, competitionID uint) (map[uint]uint, error) {
	var rows []struct {
		SeasonID uint `db:"season_id"`
		TeamID   uint `db:"team_id"`
	}

	if err := p.db.SelectContext(ctx, &rows, `
		SELECT s.season_id, st.team_id
		FROM season s
		JOIN LATERAL (
			SELECT stage_id, type FROM stage WHERE season_id = s.season_id ORDER BY "order" DESC LIMIT 1
		) last_stage ON last_stage.type = 'League'
		JOIN standing st ON st.stage_id = last_stage.stage_id AND st.position = 2
		WHERE s.competition_id = $1
			AND NOT EXISTS (SELECT 1 FROM stage WHERE season_id = s.season_id AND name = 'Final')
			AND NOT EXISTS (
				SELECT 1 FROM match WHERE stage_id = last_stage.stage_id AND match_status <> $2)`,
		competitionID, football.MatchStatusPlayed.String()); err != nil {
		return nil, err
	}

	runnersUp := make(map[uint]uint, len(rows))
	for _, row := range rows {
		runnersUp[row.SeasonID] = row.TeamID
	}

	return runnersUp, nil
}

// ListUpcomingSeasons returns the stored seasons that have not started, by
// competition and start date.
func (p Postgres) ListUpcomingSeasons(ctx context.Context) ([]football.Season, error) {
	var rows []entity.Season
	if err := p.db.SelectContext(ctx, &rows,
		`SELECT * FROM season WHERE start_date > now() ORDER BY competition_id, start_date, season_id`); err != nil {
		return nil, err
	}

	seasons := make([]football.Season, len(rows))
	for i, row := range rows {
		seasons[i] = row.ToDomain()
	}

	return seasons, nil
}

// ListRunningSeasons returns the stored seasons being played, by competition and
// start date. A season still counts for a day after its end date, so the results
// of its last match are picked up. One without dates is not running.
func (p Postgres) ListRunningSeasons(ctx context.Context) ([]football.Season, error) {
	var rows []entity.Season
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT * FROM season
		WHERE start_date <= now() AND end_date + interval '1 day' >= now()
		ORDER BY competition_id, start_date, season_id`); err != nil {
		return nil, err
	}

	seasons := make([]football.Season, len(rows))
	for i, row := range rows {
		seasons[i] = row.ToDomain()
	}

	return seasons, nil
}

// GetSeasonOverview returns a season's stored FIFA statistics, the attendance
// its matches add up to and its stages in playing order, or an error wrapping
// apperr.ErrRecordNotFound when the season is unknown.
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

// GetStageByID returns the stage with the given ID, or an error wrapping
// apperr.ErrRecordNotFound when there is none.
func (p Postgres) GetStageByID(ctx context.Context, stageID uint) (football.Stage, error) {
	var m entity.Stage
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM stage WHERE stage_id = $1`, stageID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Stage{}, fmt.Errorf("%w: stage_id %d", apperr.ErrRecordNotFound, stageID)
		}

		return football.Stage{}, err
	}

	return m.ToDomain(), nil
}

// ListStagesBySeasonID returns a season's stored stages in playing order.
func (p Postgres) ListStagesBySeasonID(ctx context.Context, seasonID uint) ([]football.Stage, error) {
	return p.listStages(ctx, seasonID)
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

// GetGroupByID returns the group with the given ID, or an error wrapping
// apperr.ErrRecordNotFound when there is none.
func (p Postgres) GetGroupByID(ctx context.Context, groupID uint) (football.Group, error) {
	var m entity.Group
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM "group" WHERE group_id = $1`, groupID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Group{}, fmt.Errorf("%w: group_id %d", apperr.ErrRecordNotFound, groupID)
		}

		return football.Group{}, err
	}

	return m.ToDomain(), nil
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
