package database

import (
	"context"

	"fifa-dataset/internal/database/entity"
	"fifa-dataset/pkg/football"

	"github.com/jmoiron/sqlx"
)

// rankingLimit caps a season ranking: the table is for the top of a metric, not
// for every one of the ~1,200 players FIFA lists.
const (
	rankingLimit = 50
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

// ListPlayerSeasonStatistics returns a player's statistics, one entry per
// edition they have data for, newest first. Goals and assists come from the
// scoring table, the one source the rest of the API shows, never from FIFA's
// own counters, so the two never disagree.
func (p Postgres) ListPlayerSeasonStatistics(ctx context.Context, playerID uint) ([]football.PlayerSeasonStatistics, error) {
	var rows []entity.PlayerSeasonStatRow
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT
			st.season_id,
			se.competition_id,
			COALESCE(EXTRACT(YEAR FROM se.start_date), 0)::bigint AS year,
			COALESCE((
				SELECT MIN(sq.team_id) FROM squad_player sq
				WHERE sq.player_id = st.player_id AND sq.season_id = st.season_id
			), 0) AS team_id,
			st.name,
			st.value
		FROM season_player_stat st
		JOIN season se ON se.season_id = st.season_id
		WHERE st.player_id = $1
		ORDER BY se.start_date DESC, st.season_id DESC, st.name`, playerID); err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		return []football.PlayerSeasonStatistics{}, nil
	}

	var scoring []entity.PlayerSeasonScoring
	if err := p.db.SelectContext(ctx, &scoring, `
		SELECT season_id, goals, assists FROM season_top_scorer WHERE player_id = $1`, playerID); err != nil {
		return nil, err
	}

	scoringBySeason := make(map[uint]entity.PlayerSeasonScoring, len(scoring))
	for _, s := range scoring {
		scoringBySeason[s.SeasonID] = s
	}

	teamIDs := make([]uint, len(rows))
	for i, row := range rows {
		teamIDs[i] = row.TeamID
	}

	teams, err := p.teamsByID(ctx, teamIDs)
	if err != nil {
		return nil, err
	}

	var seasons []football.PlayerSeasonStatistics

	index := make(map[uint]int)

	for _, row := range rows {
		i, ok := index[row.SeasonID]
		if !ok {
			i = len(seasons)
			index[row.SeasonID] = i
			seasons = append(seasons, football.PlayerSeasonStatistics{
				SeasonID: row.SeasonID, CompetitionID: row.CompetitionID, Year: row.Year, Team: teams[row.TeamID],
			})
		}

		seasons[i].Statistics = append(seasons[i].Statistics, football.Statistic{Name: row.Name, Value: row.Value})
	}

	for i := range seasons {
		if scored, ok := scoringBySeason[seasons[i].SeasonID]; ok {
			seasons[i].Statistics = withScoring(seasons[i].Statistics, scored)
		}

		seasons[i].MinutesPlayed, seasons[i].MatchesPlayed = playedOf(seasons[i].Statistics)
	}

	return seasons, nil
}

// ListSeasonPlayerStatRanking returns the best players of a season on one
// metric, highest value first, ties broken by fewer minutes. Players FIFA
// sends no positive value for are left out, and a name that FIFA sends under
// two spellings (goalkeeper saves) counts as the larger of the two.
func (p Postgres) ListSeasonPlayerStatRanking(
	ctx context.Context, seasonID uint, metric football.StatMetric,
) ([]football.PlayerStatRankingEntry, error) {
	var rows []entity.SeasonPlayerStatRanking
	if err := p.db.SelectContext(ctx, &rows, `
		WITH ranked AS (
			SELECT player_id, MAX(value) AS value
			FROM season_player_stat
			WHERE season_id = $1 AND name = ANY($2::text[])
			GROUP BY player_id
			HAVING MAX(value) > 0
		)
		SELECT
			r.player_id,
			COALESCE((
				SELECT MIN(sq.team_id) FROM squad_player sq
				WHERE sq.player_id = r.player_id AND sq.season_id = $1
			), 0) AS team_id,
			r.value,
			COALESCE((SELECT MAX(value) FROM season_player_stat
				WHERE season_id = $1 AND player_id = r.player_id AND name = $3), 0) AS minutes_played,
			COALESCE((SELECT MAX(value) FROM season_player_stat
				WHERE season_id = $1 AND player_id = r.player_id AND name = $4), 0)::bigint AS matches_played
		FROM ranked r
		JOIN player pl ON pl.player_id = r.player_id
		ORDER BY r.value DESC, minutes_played, r.player_id
		LIMIT $5`,
		seasonID, metric.Names, football.StatTimePlayed, football.StatMatchesPlayed, rankingLimit); err != nil {
		return nil, err
	}

	return hydratePlayerRankings(ctx, p, rows,
		func(r entity.SeasonPlayerStatRanking) (uint, uint) { return r.PlayerID, r.TeamID },
		func(r entity.SeasonPlayerStatRanking, pl football.Player, t football.Team) football.PlayerStatRankingEntry {
			return football.PlayerStatRankingEntry{
				Player: pl, Team: t, MatchesPlayed: r.MatchesPlayed, MinutesPlayed: r.MinutesPlayed,
				Value: metric.FromFIFA(r.Value),
			}
		})
}

// ListSeasonTeamStatRanking returns the teams of a season with the raw value
// FIFA sent for the metric and the matches each has played, in no particular
// order: the metric decides the unit, the per-match average and the order
// (TeamStatMetric.Rank). The -1 entry (team 0) is not a team and is left out.
func (p Postgres) ListSeasonTeamStatRanking(
	ctx context.Context, seasonID uint, metric football.TeamStatMetric,
) ([]football.TeamStatRankingEntry, error) {
	var rows []entity.SeasonTeamStatRanking
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT
			s.team_id,
			MAX(s.value) AS value,
			COALESCE((SELECT MAX(value) FROM season_team_stat
				WHERE season_id = $1 AND team_id = s.team_id AND name = $3), 0)::bigint AS matches_played
		FROM season_team_stat s
		WHERE s.season_id = $1 AND s.team_id <> 0 AND s.name = ANY($2::text[])
		GROUP BY s.team_id
		ORDER BY s.team_id`,
		seasonID, metric.Names, football.StatMatchesPlayed); err != nil {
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

	entries := make([]football.TeamStatRankingEntry, len(rows))
	for i, row := range rows {
		entries[i] = football.TeamStatRankingEntry{Team: teams[row.TeamID], MatchesPlayed: row.MatchesPlayed, Value: row.Value}
	}

	return entries, nil
}

// ListSeasonPowerRanking returns the best players of a season in one power
// ranking category, by FIFA's rank, at most limit of them. An edition with no
// power ranking answers an empty list.
func (p Postgres) ListSeasonPowerRanking(
	ctx context.Context, seasonID uint, category string, limit uint,
) ([]football.SeasonPowerRankingEntry, error) {
	var rows []entity.SeasonPowerRanking
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT season_id, player_id, category, team_id, score, rank, rank_change, rank_within_team
		FROM season_power_ranking
		WHERE season_id = $1 AND category = $2 AND rank > 0
		ORDER BY rank, player_id
		LIMIT $3`,
		seasonID, category, limit); err != nil {
		return nil, err
	}

	return hydratePlayerRankings(ctx, p, rows,
		func(r entity.SeasonPowerRanking) (uint, uint) { return r.PlayerID, r.TeamID },
		func(r entity.SeasonPowerRanking, pl football.Player, t football.Team) football.SeasonPowerRankingEntry {
			entry := football.SeasonPowerRankingEntry{Rank: r.Rank, Player: pl, Team: t, Score: r.Score}
			if r.RankChange.Valid {
				change := int(r.RankChange.Int64)
				entry.RankChange = &change
			}

			return entry
		})
}

// withScoring replaces FIFA's Goals and Assists with the scoring table's.
func withScoring(stats []football.Statistic, scored entity.PlayerSeasonScoring) []football.Statistic {
	set := func(name string, value uint) {
		for i := range stats {
			if stats[i].Name == name {
				stats[i].Value = float64(value)

				return
			}
		}

		stats = append(stats, football.Statistic{Name: name, Value: float64(value)})
	}

	set(football.StatGoals, scored.Goals)
	set(football.StatAssists, scored.Assists)

	return stats
}

// playedOf reads the minutes and matches a statistics list carries.
func playedOf(stats []football.Statistic) (float64, uint) {
	var (
		minutes float64
		matches uint
	)

	for _, s := range stats {
		switch s.Name {
		case football.StatTimePlayed:
			minutes = s.Value
		case football.StatMatchesPlayed:
			matches = uint(s.Value)
		}
	}

	return minutes, matches
}
