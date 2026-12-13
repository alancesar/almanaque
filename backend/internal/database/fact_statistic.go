package database

import (
	"context"

	"fifa-dataset/internal/database/entity"
	"fifa-dataset/pkg/football"

	"github.com/jmoiron/sqlx"
)

// SaveMatchStatistics stores a match's advanced statistics and power ranking in
// a single transaction; rows that already exist are updated, so a re-run
// refreshes the values and never duplicates them.
func (p Postgres) SaveMatchStatistics(ctx context.Context, s football.MatchStatistics) error {
	var teamRows []entity.MatchTeamStat

	for _, team := range s.Teams {
		for _, stat := range team.Statistics {
			teamRows = append(teamRows, entity.NewMatchTeamStat(s.MatchID, team.TeamID, stat))
		}
	}

	var playerRows []entity.MatchPlayerStat

	for _, player := range s.Players {
		for _, stat := range player.Statistics {
			playerRows = append(playerRows, entity.NewMatchPlayerStat(s.MatchID, player.PlayerID, stat))
		}
	}

	rankingRows := make([]entity.MatchPowerRanking, len(s.PowerRanking.Entries))
	for i, entry := range s.PowerRanking.Entries {
		rankingRows[i] = entity.NewMatchPowerRanking(s.MatchID, entry)
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		if err := execBatch(ctx, tx, `
			INSERT INTO match_team_stat (match_id, team_id, name, value)
			VALUES (:match_id, :team_id, :name, :value)
			ON CONFLICT (match_id, team_id, name) DO UPDATE SET value = EXCLUDED.value`, teamRows); err != nil {
			return err
		}

		if err := execBatch(ctx, tx, `
			INSERT INTO match_player_stat (match_id, player_id, name, value)
			VALUES (:match_id, :player_id, :name, :value)
			ON CONFLICT (match_id, player_id, name) DO UPDATE SET value = EXCLUDED.value`, playerRows); err != nil {
			return err
		}

		return execBatch(ctx, tx, `
			INSERT INTO match_power_ranking (
				match_id, player_id, category, team_id, score, rank, rank_change, rank_within_team
			) VALUES (
				:match_id, :player_id, :category, :team_id, :score, :rank, :rank_change, :rank_within_team
			)
			ON CONFLICT (match_id, player_id, category) DO UPDATE SET
				team_id = EXCLUDED.team_id, score = EXCLUDED.score, rank = EXCLUDED.rank,
				rank_change = EXCLUDED.rank_change, rank_within_team = EXCLUDED.rank_within_team`, rankingRows)
	})
}

// SaveSeasonStatistics stores a season's advanced statistics and power ranking
// in a single transaction; rows that already exist are updated.
func (p Postgres) SaveSeasonStatistics(ctx context.Context, s football.SeasonStatistics) error {
	var teamRows []entity.SeasonTeamStat

	for _, team := range s.Teams {
		for _, stat := range team.Statistics {
			teamRows = append(teamRows, entity.NewSeasonTeamStat(s.SeasonID, team.TeamID, stat))
		}
	}

	var playerRows []entity.SeasonPlayerStat

	for _, player := range s.Players {
		for _, stat := range player.Statistics {
			playerRows = append(playerRows, entity.NewSeasonPlayerStat(s.SeasonID, player.PlayerID, stat))
		}
	}

	rankingRows := make([]entity.SeasonPowerRanking, len(s.PowerRanking.Entries))
	for i, entry := range s.PowerRanking.Entries {
		rankingRows[i] = entity.NewSeasonPowerRanking(s.SeasonID, entry)
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		if err := execBatch(ctx, tx, `
			INSERT INTO season_team_stat (season_id, team_id, name, value)
			VALUES (:season_id, :team_id, :name, :value)
			ON CONFLICT (season_id, team_id, name) DO UPDATE SET value = EXCLUDED.value`, teamRows); err != nil {
			return err
		}

		if err := execBatch(ctx, tx, `
			INSERT INTO season_player_stat (season_id, player_id, name, value)
			VALUES (:season_id, :player_id, :name, :value)
			ON CONFLICT (season_id, player_id, name) DO UPDATE SET value = EXCLUDED.value`, playerRows); err != nil {
			return err
		}

		return execBatch(ctx, tx, `
			INSERT INTO season_power_ranking (
				season_id, player_id, category, team_id, score, rank, rank_change, rank_within_team
			) VALUES (
				:season_id, :player_id, :category, :team_id, :score, :rank, :rank_change, :rank_within_team
			)
			ON CONFLICT (season_id, player_id, category) DO UPDATE SET
				team_id = EXCLUDED.team_id, score = EXCLUDED.score, rank = EXCLUDED.rank,
				rank_change = EXCLUDED.rank_change, rank_within_team = EXCLUDED.rank_within_team`, rankingRows)
	})
}

// ListMatchesMissingStatistics returns a season's played matches that have an
// IdIFES but no stored team statistics yet, in kickoff order. A match FIFA has
// no statistics for stays on the list, so it is tried again on the next run.
func (p Postgres) ListMatchesMissingStatistics(ctx context.Context, seasonID uint) ([]football.Match, error) {
	var rows []entity.Match
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT * FROM match m
		WHERE m.season_id = $1
		  AND m.match_status = $2
		  AND m.ifes_id IS NOT NULL
		  AND NOT EXISTS (SELECT 1 FROM match_team_stat s WHERE s.match_id = m.match_id)
		ORDER BY m.date, m.match_number, m.match_id`,
		seasonID, football.MatchStatusPlayed.String()); err != nil {
		return nil, err
	}

	matches := make([]football.Match, len(rows))
	for i, row := range rows {
		matches[i] = row.ToDomain()
	}

	return matches, nil
}
