package database

import (
	"context"

	"almanaque/internal/database/entity"
	"almanaque/pkg/football"
	"almanaque/pkg/job"

	"github.com/jmoiron/sqlx"
)

type (
	seasonPlayerKey struct {
		seasonID uint
		playerID uint
	}
)

// SaveSeasonStats stores FIFA's statistics of a season; a row already stored is
// updated, except a derived one (see RecomputeSeasonStats) when FIFA sends no
// matches played: that zero would erase the recomputed numbers. FIFA numbers
// with matches played take the row back.
func (p Postgres) SaveSeasonStats(ctx context.Context, stats football.SeasonStats) error {
	m := entity.NewSeasonStats(stats)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO season_stats (
			season_id, avg_attendance, avg_total_attempts, goals_per_match, goals_scored, matches_played,
			qualified_teams, red_cards_per_match, yellow_cards_per_match, start_date, end_date, source
		) VALUES (
			:season_id, :avg_attendance, :avg_total_attempts, :goals_per_match, :goals_scored, :matches_played,
			:qualified_teams, :red_cards_per_match, :yellow_cards_per_match, :start_date, :end_date, :source
		)
		ON CONFLICT (season_id) DO UPDATE SET
			avg_attendance = EXCLUDED.avg_attendance, avg_total_attempts = EXCLUDED.avg_total_attempts,
			goals_per_match = EXCLUDED.goals_per_match, goals_scored = EXCLUDED.goals_scored,
			matches_played = EXCLUDED.matches_played, qualified_teams = EXCLUDED.qualified_teams,
			red_cards_per_match = EXCLUDED.red_cards_per_match,
			yellow_cards_per_match = EXCLUDED.yellow_cards_per_match,
			start_date = EXCLUDED.start_date, end_date = EXCLUDED.end_date, source = EXCLUDED.source
		WHERE season_stats.source <> 'derived' OR EXCLUDED.matches_played > 0`, m)

	return err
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

// SaveThirdPlaceStandings replaces a season's ranking of third-placed teams in
// a single transaction. An empty ranking leaves what is stored alone: FIFA
// answers empty for an edition without the ranking, and for one whose groups
// have not started.
func (p Postgres) SaveThirdPlaceStandings(ctx context.Context, seasonID uint, standings []football.Standing) error {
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
		if _, err := tx.ExecContext(ctx, `DELETE FROM third_place_standing WHERE season_id = $1`, seasonID); err != nil {
			return err
		}

		return execBatch(ctx, tx, `
			INSERT INTO third_place_standing (
				season_id, competition_id, stage_id, group_id, team_id, "position", played, won, drawn, lost,
				goals_for, goals_against, goal_difference, points, qualification_status,
				fair_play_coefficient, team_conduct_score
			) VALUES (
				:season_id, :competition_id, :stage_id, :group_id, :team_id, :position, :played, :won, :drawn, :lost,
				:goals_for, :goals_against, :goal_difference, :points, :qualification_status,
				:fair_play_coefficient, :team_conduct_score
			)`, rows)
	})
}

// ListThirdPlaceStandings returns a season's ranking of third-placed teams,
// best first, each with its team and group. An edition without the ranking
// returns an empty slice.
func (p Postgres) ListThirdPlaceStandings(ctx context.Context, seasonID uint) ([]football.ThirdPlaceEntry, error) {
	var rows []entity.Standing
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT * FROM third_place_standing WHERE season_id = $1 ORDER BY "position", team_id`, seasonID); err != nil {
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

	entries := make([]football.ThirdPlaceEntry, len(rows))

	for i, row := range rows {
		entries[i] = football.ThirdPlaceEntry{
			StandingEntry: football.StandingEntry{Standing: row.ToDomain(), Team: teams[row.TeamID]},
		}

		if groupID, ok := nullID(row.GroupID); ok {
			entries[i].Group = groupByID[groupID]
		}
	}

	return entries, nil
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

	return hydratePlayerRankings(ctx, p, rows,
		func(r entity.SeasonTopScorer) (uint, uint) { return r.PlayerID, r.TeamID },
		func(r entity.SeasonTopScorer, pl football.Player, t football.Team) football.TopScorerEntry {
			return football.TopScorerEntry{TopScorer: r.ToDomain(), Player: pl, Team: t}
		})
}

// SaveTopScorers stores a season's scoring table in a single transaction; rows
// already stored are updated. A derived row (see RecomputeSeasonStats) is left
// alone when FIFA sends no matches played for it, and a penalty_goals of 0
// (FIFA sends null for a running season) never replaces the stored count.
func (p Postgres) SaveTopScorers(ctx context.Context, scorers []football.TopScorer) error {
	return savePlayerRankings(ctx, p, scorers, false,
		func(s football.TopScorer) seasonPlayerKey { return seasonPlayerKeyOf(s.PlayerRanking) },
		entity.NewSeasonTopScorer, `
			INSERT INTO season_top_scorer (
				season_id, player_id, team_id, rank, matches_played, minutes_played, goals, assists,
				penalty_goals, attempts, attempts_on_target, source
			) VALUES (
				:season_id, :player_id, :team_id, :rank, :matches_played, :minutes_played, :goals, :assists,
				:penalty_goals, :attempts, :attempts_on_target, :source
			)
			ON CONFLICT (season_id, player_id) DO UPDATE SET
				team_id = EXCLUDED.team_id, rank = EXCLUDED.rank, matches_played = EXCLUDED.matches_played,
				minutes_played = EXCLUDED.minutes_played, goals = EXCLUDED.goals, assists = EXCLUDED.assists,
				penalty_goals = CASE WHEN EXCLUDED.penalty_goals = 0
					THEN season_top_scorer.penalty_goals ELSE EXCLUDED.penalty_goals END,
				attempts = EXCLUDED.attempts, attempts_on_target = EXCLUDED.attempts_on_target,
				source = EXCLUDED.source
			WHERE season_top_scorer.source <> 'derived' OR EXCLUDED.matches_played > 0`)
}

// ListSeasonIDs returns the ID of every stored season, in ascending order.
func (p Postgres) ListSeasonIDs(ctx context.Context) ([]uint, error) {
	ids := make([]uint, 0)
	if err := p.db.SelectContext(ctx, &ids, `SELECT season_id FROM season ORDER BY season_id`); err != nil {
		return nil, err
	}

	return ids, nil
}

// RecomputeSeasonStats derives a season's season_stats row and its
// season_top_scorer rows from the stored matches, goals, assists, bookings and
// lineups, in a single transaction, and marks what it writes as derived.
// Unless force is set it only fills what FIFA left empty: a season_stats row
// that is missing or has no matches played, top scorer rows that are missing or
// have no matches played, and the penalty goals of rows FIFA sent as zero.
// Derived rows are always refreshed. avg_total_attempts, minutes_played,
// attempts and attempts_on_target cannot be derived and are never touched. It
// also fills a missing champion (see deriveSeasonChampion).
func (p Postgres) RecomputeSeasonStats(ctx context.Context, seasonID uint, force bool) (job.SeasonRecompute, error) {
	result := job.SeasonRecompute{SeasonID: seasonID}

	err := p.withTx(ctx, func(tx *sqlx.Tx) error {
		res, err := tx.ExecContext(ctx, `
			WITH played AS (
				SELECT match_id, attendance, date, regular_score_home + regular_score_away AS goals
				FROM match WHERE season_id = $1 AND match_status = 'Played'
			),
			cards AS (
				SELECT
					COUNT(*) FILTER (WHERE b.card IN ('Yellow', 'DoubleYellow')) AS yellow,
					COUNT(*) FILTER (WHERE b.card = 'Red') AS red
				FROM match_booking b JOIN played pl ON pl.match_id = b.match_id
			),
			teams AS (
				SELECT COUNT(DISTINCT t) AS n FROM (
					SELECT home_team_id AS t FROM match WHERE season_id = $1
					UNION ALL
					SELECT away_team_id FROM match WHERE season_id = $1
				) x WHERE t <> 0
			)
			INSERT INTO season_stats (
				season_id, avg_attendance, goals_per_match, goals_scored, matches_played, qualified_teams,
				red_cards_per_match, yellow_cards_per_match, start_date, end_date, source
			)
			SELECT
				$1,
				COALESCE(ROUND(AVG(pl.attendance) FILTER (WHERE pl.attendance > 0)), 0),
				SUM(pl.goals)::double precision / COUNT(*),
				SUM(pl.goals),
				COUNT(*),
				(SELECT n FROM teams),
				(SELECT red FROM cards)::double precision / COUNT(*),
				(SELECT yellow FROM cards)::double precision / COUNT(*),
				MIN(pl.date),
				MAX(pl.date),
				'derived'
			FROM played pl
			HAVING COUNT(*) > 0
			ON CONFLICT (season_id) DO UPDATE SET
				avg_attendance = EXCLUDED.avg_attendance, goals_per_match = EXCLUDED.goals_per_match,
				goals_scored = EXCLUDED.goals_scored, matches_played = EXCLUDED.matches_played,
				qualified_teams = EXCLUDED.qualified_teams, red_cards_per_match = EXCLUDED.red_cards_per_match,
				yellow_cards_per_match = EXCLUDED.yellow_cards_per_match,
				start_date = COALESCE(season_stats.start_date, EXCLUDED.start_date),
				end_date = COALESCE(season_stats.end_date, EXCLUDED.end_date),
				source = 'derived'
			WHERE $2::boolean OR season_stats.source = 'derived' OR season_stats.matches_played = 0`, seasonID, force)
		if err != nil {
			return err
		}

		statsRows, err := res.RowsAffected()
		if err != nil {
			return err
		}

		result.StatsWritten = statsRows > 0

		written, err := recomputeTopScorers(ctx, tx, seasonID, force)
		if err != nil {
			return err
		}

		result.ScorersWritten = written

		champion, err := deriveSeasonChampion(ctx, tx, seasonID)
		if err != nil {
			return err
		}

		result.ChampionWritten = champion

		return nil
	})

	return result, err
}

// ListTopAssists returns a season's assists table, derived from match_assist
// (complete, including players with zero goals) and falling back to
// season_top_scorer for editions whose timeline carries no assist events (e.g.
// 2018).
func (p Postgres) ListTopAssists(ctx context.Context, seasonID uint) ([]football.TopAssistEntry, error) {
	var rows []entity.SeasonTopAssist
	if err := p.db.SelectContext(ctx, &rows, `
		WITH assist_counts AS (
			SELECT
				ma.season_id,
				ma.assist_player_id AS player_id,
				MIN(ma.team_id) AS team_id,
				COUNT(*) AS assists
			FROM match_assist ma
			WHERE ma.season_id = $1
			GROUP BY ma.season_id, ma.assist_player_id
		),
		matches_played AS (
			SELECT mp.player_id, COUNT(DISTINCT mp.match_id) AS matches_played
			FROM match_player mp
			WHERE mp.season_id = $1
				AND (mp.status = 'Start' OR mp.field_status = 'In')
				AND mp.player_id IN (SELECT player_id FROM assist_counts)
			GROUP BY mp.player_id
		),
		goals_scored AS (
			SELECT mg.player_id, COUNT(*) AS goals
			FROM match_goal mg
			WHERE mg.season_id = $1
				AND mg.period <> 'PenaltyShootout'
				AND mg.type <> 'Own'
				AND mg.player_id IN (SELECT player_id FROM assist_counts)
			GROUP BY mg.player_id
		)
		SELECT
			ac.season_id,
			ac.player_id,
			ac.team_id,
			RANK() OVER (
				ORDER BY ac.assists DESC,
					COALESCE(gs.goals, 0) DESC,
					COALESCE(ts.matches_played, ta.matches_played, mp.matches_played, 0) ASC
			) AS rank,
			COALESCE(ts.matches_played, ta.matches_played, mp.matches_played, 0) AS matches_played,
			COALESCE(ts.minutes_played, ta.minutes_played, 0) AS minutes_played,
			COALESCE(gs.goals, 0) AS goals,
			ac.assists
		FROM assist_counts ac
		LEFT JOIN matches_played mp ON mp.player_id = ac.player_id
		LEFT JOIN goals_scored gs ON gs.player_id = ac.player_id
		LEFT JOIN season_top_scorer ts ON ts.season_id = ac.season_id AND ts.player_id = ac.player_id
		LEFT JOIN season_top_attempt ta ON ta.season_id = ac.season_id AND ta.player_id = ac.player_id
		ORDER BY ac.assists DESC, goals DESC, matches_played ASC, ac.player_id ASC`, seasonID); err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		if err := p.db.SelectContext(ctx, &rows, `
			SELECT
				season_id,
				player_id,
				team_id,
				RANK() OVER (ORDER BY assists DESC, goals DESC, matches_played ASC) AS rank,
				matches_played,
				minutes_played,
				goals,
				assists
			FROM season_top_scorer
			WHERE season_id = $1 AND assists > 0
			ORDER BY assists DESC, goals DESC, matches_played ASC, player_id ASC`, seasonID); err != nil {
			return nil, err
		}
	}

	return hydratePlayerRankings(ctx, p, rows,
		func(r entity.SeasonTopAssist) (uint, uint) { return r.PlayerID, r.TeamID },
		func(r entity.SeasonTopAssist, pl football.Player, t football.Team) football.TopAssistEntry {
			return football.TopAssistEntry{TopAssist: r.ToDomain(), Player: pl, Team: t}
		})
}

// ListTopAttempts returns a season's attempts table by FIFA's rank, each line
// with its player and team.
func (p Postgres) ListTopAttempts(ctx context.Context, seasonID uint) ([]football.TopAttemptEntry, error) {
	var rows []entity.SeasonTopAttempt
	if err := p.db.SelectContext(ctx, &rows,
		`SELECT * FROM season_top_attempt WHERE season_id = $1 ORDER BY rank, attempts DESC, player_id`, seasonID); err != nil {
		return nil, err
	}

	return hydratePlayerRankings(ctx, p, rows,
		func(r entity.SeasonTopAttempt) (uint, uint) { return r.PlayerID, r.TeamID },
		func(r entity.SeasonTopAttempt, pl football.Player, t football.Team) football.TopAttemptEntry {
			return football.TopAttemptEntry{TopAttempt: r.ToDomain(), Player: pl, Team: t}
		})
}

// SaveTopAttempts stores a season's attempts table in a single transaction;
// rows for IDs missing from player are skipped and existing rows are updated.
func (p Postgres) SaveTopAttempts(ctx context.Context, attempts []football.TopAttempt) error {
	return savePlayerRankings(ctx, p, attempts, true,
		func(a football.TopAttempt) seasonPlayerKey { return seasonPlayerKeyOf(a.PlayerRanking) },
		entity.NewSeasonTopAttempt, `
			INSERT INTO season_top_attempt (
				season_id, player_id, team_id, rank, matches_played, minutes_played, attempts,
				attempts_on_target, attempts_off_target, attempts_woodwork, attempts_blocked
			) VALUES (
				:season_id, :player_id, :team_id, :rank, :matches_played, :minutes_played, :attempts,
				:attempts_on_target, :attempts_off_target, :attempts_woodwork, :attempts_blocked
			)
			ON CONFLICT (season_id, player_id) DO UPDATE SET
				team_id = EXCLUDED.team_id, rank = EXCLUDED.rank, matches_played = EXCLUDED.matches_played,
				minutes_played = EXCLUDED.minutes_played, attempts = EXCLUDED.attempts,
				attempts_on_target = EXCLUDED.attempts_on_target,
				attempts_off_target = EXCLUDED.attempts_off_target,
				attempts_woodwork = EXCLUDED.attempts_woodwork,
				attempts_blocked = EXCLUDED.attempts_blocked`)
}

// ListTopCards returns a season's disciplinary cards table by FIFA's rank,
// each line with its player and team.
func (p Postgres) ListTopCards(ctx context.Context, seasonID uint) ([]football.TopCardEntry, error) {
	var rows []entity.SeasonTopCard
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT * FROM season_top_card
		WHERE season_id = $1
		ORDER BY rank, red_cards DESC, double_yellow_cards DESC, yellow_cards DESC, player_id`, seasonID); err != nil {
		return nil, err
	}

	return hydratePlayerRankings(ctx, p, rows,
		func(r entity.SeasonTopCard) (uint, uint) { return r.PlayerID, r.TeamID },
		func(r entity.SeasonTopCard, pl football.Player, t football.Team) football.TopCardEntry {
			return football.TopCardEntry{TopCard: r.ToDomain(), Player: pl, Team: t}
		})
}

// SaveTopCards stores a season's disciplinary cards table in a single
// transaction; rows for non-player IDs (such as booked coaches in 2026) are
// skipped so the player FK is never violated, and existing rows are updated.
func (p Postgres) SaveTopCards(ctx context.Context, cards []football.TopCard) error {
	return savePlayerRankings(ctx, p, cards, true,
		func(c football.TopCard) seasonPlayerKey { return seasonPlayerKeyOf(c.PlayerRanking) },
		entity.NewSeasonTopCard, `
			INSERT INTO season_top_card (
				season_id, player_id, team_id, rank, matches_played, minutes_played, yellow_cards,
				double_yellow_cards, red_cards, fouls_committed, fouls_suffered
			) VALUES (
				:season_id, :player_id, :team_id, :rank, :matches_played, :minutes_played, :yellow_cards,
				:double_yellow_cards, :red_cards, :fouls_committed, :fouls_suffered
			)
			ON CONFLICT (season_id, player_id) DO UPDATE SET
				team_id = EXCLUDED.team_id, rank = EXCLUDED.rank, matches_played = EXCLUDED.matches_played,
				minutes_played = EXCLUDED.minutes_played, yellow_cards = EXCLUDED.yellow_cards,
				double_yellow_cards = EXCLUDED.double_yellow_cards, red_cards = EXCLUDED.red_cards,
				fouls_committed = EXCLUDED.fouls_committed, fouls_suffered = EXCLUDED.fouls_suffered`)
}

// ListTopSavers returns a season's goalkeeper saves table by FIFA's rank, each
// line with its player and team.
func (p Postgres) ListTopSavers(ctx context.Context, seasonID uint) ([]football.TopSaverEntry, error) {
	var rows []entity.SeasonTopSaver
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT * FROM season_top_saver
		WHERE season_id = $1
		ORDER BY rank, saves DESC, saves_rate DESC, player_id`, seasonID); err != nil {
		return nil, err
	}

	return hydratePlayerRankings(ctx, p, rows,
		func(r entity.SeasonTopSaver) (uint, uint) { return r.PlayerID, r.TeamID },
		func(r entity.SeasonTopSaver, pl football.Player, t football.Team) football.TopSaverEntry {
			return football.TopSaverEntry{TopSaver: r.ToDomain(), Player: pl, Team: t}
		})
}

// SaveTopSavers stores a season's goalkeeper saves table in a single
// transaction; rows for IDs missing from player are skipped and existing rows
// are updated.
func (p Postgres) SaveTopSavers(ctx context.Context, savers []football.TopSaver) error {
	return savePlayerRankings(ctx, p, savers, true,
		func(s football.TopSaver) seasonPlayerKey { return seasonPlayerKeyOf(s.PlayerRanking) },
		entity.NewSeasonTopSaver, `
			INSERT INTO season_top_saver (
				season_id, player_id, team_id, rank, matches_played, minutes_played, saves, saves_rate
			) VALUES (
				:season_id, :player_id, :team_id, :rank, :matches_played, :minutes_played, :saves, :saves_rate
			)
			ON CONFLICT (season_id, player_id) DO UPDATE SET
				team_id = EXCLUDED.team_id, rank = EXCLUDED.rank, matches_played = EXCLUDED.matches_played,
				minutes_played = EXCLUDED.minutes_played, saves = EXCLUDED.saves,
				saves_rate = EXCLUDED.saves_rate`)
}

func (p Postgres) hydratePlayersAndTeams(
	ctx context.Context,
	playerIDs, teamIDs []uint,
) (map[uint]football.Player, map[uint]football.Team, error) {
	players, err := p.playersByID(ctx, playerIDs)
	if err != nil {
		return nil, nil, err
	}

	teams, err := p.teamsByID(ctx, teamIDs)
	if err != nil {
		return nil, nil, err
	}

	return players, teams, nil
}

// recomputeTopScorers derives the season's scoring table: one row per player
// with an in-play goal (shootout kicks and own goals excluded), appearances as
// a starter or a substitute who came on. It returns how many rows it wrote.
func recomputeTopScorers(ctx context.Context, tx *sqlx.Tx, seasonID uint, force bool) (uint, error) {
	const derived = `
		WITH goals AS (
			SELECT
				player_id,
				MIN(player_team_id) AS team_id,
				COUNT(*) AS goals,
				COUNT(*) FILTER (WHERE type IN ('Penalty', 'SecondPenalty')) AS penalty_goals
			FROM match_goal
			WHERE season_id = $1 AND period <> 'PenaltyShootout' AND type <> 'Own'
			GROUP BY player_id
		),
		assists AS (
			SELECT assist_player_id AS player_id, COUNT(*) AS assists
			FROM match_assist WHERE season_id = $1 GROUP BY assist_player_id
		),
		appearances AS (
			SELECT player_id, COUNT(DISTINCT match_id) AS matches_played FROM (
				SELECT player_id, match_id FROM match_player WHERE season_id = $1 AND status = 'Start'
				UNION
				SELECT player_on_id, match_id FROM match_substitution
				WHERE season_id = $1 AND player_on_id IS NOT NULL
			) a GROUP BY player_id
		),
		derived AS (
			SELECT
				g.player_id, g.team_id, g.goals, g.penalty_goals,
				COALESCE(a.assists, 0) AS assists,
				COALESCE(ap.matches_played, 0) AS matches_played
			FROM goals g
			LEFT JOIN assists a ON a.player_id = g.player_id
			LEFT JOIN appearances ap ON ap.player_id = g.player_id
		)`

	res, err := tx.ExecContext(ctx, derived+`
		INSERT INTO season_top_scorer (
			season_id, player_id, team_id, matches_played, goals, assists, penalty_goals, source
		)
		SELECT $1, player_id, team_id, matches_played, goals, assists, penalty_goals, 'derived' FROM derived
		ON CONFLICT (season_id, player_id) DO UPDATE SET
			team_id = EXCLUDED.team_id, matches_played = EXCLUDED.matches_played, goals = EXCLUDED.goals,
			assists = EXCLUDED.assists, penalty_goals = EXCLUDED.penalty_goals, source = 'derived'
		WHERE $2::boolean OR season_top_scorer.source = 'derived' OR season_top_scorer.matches_played = 0`,
		seasonID, force)
	if err != nil {
		return 0, err
	}

	inserted, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	// FIFA's rows keep its numbers; only the penalty goals it sent as null
	// (stored as 0) are filled in.
	res, err = tx.ExecContext(ctx, derived+`
		UPDATE season_top_scorer ts SET penalty_goals = d.penalty_goals
		FROM derived d
		WHERE ts.season_id = $1 AND ts.player_id = d.player_id AND ts.source = 'fifa'
			AND ts.penalty_goals = 0 AND d.penalty_goals > 0 AND NOT $2::boolean`, seasonID, force)
	if err != nil {
		return 0, err
	}

	filled, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	// Ranks follow FIFA's order (goals, assists, fewer minutes) and are only
	// reshuffled when derived rows joined the table.
	if inserted > 0 {
		if _, err := tx.ExecContext(ctx, `
			UPDATE season_top_scorer ts SET rank = r.rk
			FROM (
				SELECT player_id, RANK() OVER (ORDER BY goals DESC, assists DESC, minutes_played ASC) AS rk
				FROM season_top_scorer WHERE season_id = $1
			) r
			WHERE ts.season_id = $1 AND ts.player_id = r.player_id AND ts.rank <> r.rk`, seasonID); err != nil {
			return 0, err
		}
	}

	return uint(inserted + filled), nil //nolint:gosec // row counts are never negative
}

func seasonPlayerKeyOf(r football.PlayerRanking) seasonPlayerKey {
	return seasonPlayerKey{seasonID: r.SeasonID, playerID: r.PlayerID}
}

func hydratePlayerRankings[Row, Entry any](
	ctx context.Context,
	p Postgres,
	rows []Row,
	idsFn func(Row) (uint, uint),
	buildFn func(Row, football.Player, football.Team) Entry,
) ([]Entry, error) {
	playerIDs := make([]uint, len(rows))
	teamIDs := make([]uint, len(rows))

	for i, row := range rows {
		playerIDs[i], teamIDs[i] = idsFn(row)
	}

	players, teams, err := p.hydratePlayersAndTeams(ctx, playerIDs, teamIDs)
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, len(rows))
	for i, row := range rows {
		playerID, teamID := idsFn(row)
		entries[i] = buildFn(row, players[playerID], teams[teamID])
	}

	return entries, nil
}

func savePlayerRankings[In, Row any](
	ctx context.Context,
	p Postgres,
	items []In,
	filterPlayers bool,
	keyFn func(In) seasonPlayerKey,
	mapFn func(In) Row,
	query string,
) error {
	if len(items) == 0 {
		return nil
	}

	if filterPlayers {
		var err error

		items, err = filterKnownPlayers(ctx, p, items, func(item In) uint {
			return keyFn(item).playerID
		})
		if err != nil || len(items) == 0 {
			return err
		}
	}

	rows := dedupeByKey(items, keyFn, mapFn)

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, query, rows)
	})
}

// filterKnownPlayers keeps only items whose player ID exists in the player
// table, preventing FK failures when FIFA includes staff (e.g. booked coaches)
// or unregistered players in seasonal ranking payloads.
func filterKnownPlayers[T any](ctx context.Context, p Postgres, items []T, idFn func(T) uint) ([]T, error) {
	ids := make([]uint, len(items))
	for i, item := range items {
		ids[i] = idFn(item)
	}

	known, err := p.playersByID(ctx, ids)
	if err != nil {
		return nil, err
	}

	filtered := make([]T, 0, len(items))
	for _, item := range items {
		if _, ok := known[idFn(item)]; ok {
			filtered = append(filtered, item)
		}
	}

	return filtered, nil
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

// deriveSeasonChampion names the champion of an edition FIFA names none for
// and that has no "Final" stage: when its last stage is a league (the 1950
// World Cup's final round) and every match of it is played, the team first in
// that stage's table is the champion. A champion FIFA sent is never replaced.
func deriveSeasonChampion(ctx context.Context, tx *sqlx.Tx, seasonID uint) (bool, error) {
	res, err := tx.ExecContext(ctx, `
		WITH last_stage AS (
			SELECT stage_id FROM stage WHERE season_id = $1 ORDER BY "order" DESC LIMIT 1
		)
		UPDATE season SET champion_team_id = (
			SELECT st.team_id FROM standing st
			WHERE st.stage_id = (SELECT stage_id FROM last_stage) AND st.position = 1
		), updated_at = now()
		WHERE season_id = $1
			AND champion_team_id IS NULL
			AND NOT EXISTS (SELECT 1 FROM stage WHERE season_id = $1 AND name = 'Final')
			AND EXISTS (SELECT 1 FROM stage WHERE stage_id = (SELECT stage_id FROM last_stage) AND type = 'League')
			AND NOT EXISTS (
				SELECT 1 FROM match WHERE stage_id = (SELECT stage_id FROM last_stage) AND match_status <> 'Played')
			AND EXISTS (
				SELECT 1 FROM standing WHERE stage_id = (SELECT stage_id FROM last_stage) AND position = 1)`, seasonID)
	if err != nil {
		return false, err
	}

	rows, err := res.RowsAffected()

	return rows > 0, err
}
