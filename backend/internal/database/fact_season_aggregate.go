package database

import (
	"context"

	"fifa-dataset/internal/database/entity"
	"fifa-dataset/pkg/football"

	"github.com/jmoiron/sqlx"
)

type (
	seasonPlayerKey struct {
		seasonID uint
		playerID uint
	}
)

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

	players, teams, err := p.hydratePlayersAndTeams(ctx, playerIDs, teamIDs)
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

// SaveTopScorers stores a season's scoring table in a single transaction; rows
// already stored are updated.
func (p Postgres) SaveTopScorers(ctx context.Context, scorers []football.TopScorer) error {
	if len(scorers) == 0 {
		return nil
	}

	rows := dedupeByKey(scorers, func(s football.TopScorer) seasonPlayerKey {
		return seasonPlayerKey{seasonID: s.SeasonID, playerID: s.PlayerID}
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

	playerIDs := make([]uint, len(rows))
	teamIDs := make([]uint, len(rows))

	for i, row := range rows {
		playerIDs[i] = row.PlayerID
		teamIDs[i] = row.TeamID
	}

	players, teams, err := p.hydratePlayersAndTeams(ctx, playerIDs, teamIDs)
	if err != nil {
		return nil, err
	}

	assists := make([]football.TopAssistEntry, len(rows))
	for i, row := range rows {
		assists[i] = football.TopAssistEntry{
			TopAssist: row.ToDomain(),
			Player:    players[row.PlayerID],
			Team:      teams[row.TeamID],
		}
	}

	return assists, nil
}

// ListTopAttempts returns a season's attempts table by FIFA's rank, each line
// with its player and team.
func (p Postgres) ListTopAttempts(ctx context.Context, seasonID uint) ([]football.TopAttemptEntry, error) {
	var rows []entity.SeasonTopAttempt
	if err := p.db.SelectContext(ctx, &rows,
		`SELECT * FROM season_top_attempt WHERE season_id = $1 ORDER BY rank, attempts DESC, player_id`, seasonID); err != nil {
		return nil, err
	}

	playerIDs := make([]uint, len(rows))
	teamIDs := make([]uint, len(rows))

	for i, row := range rows {
		playerIDs[i] = row.PlayerID
		teamIDs[i] = row.TeamID
	}

	players, teams, err := p.hydratePlayersAndTeams(ctx, playerIDs, teamIDs)
	if err != nil {
		return nil, err
	}

	attempts := make([]football.TopAttemptEntry, len(rows))
	for i, row := range rows {
		attempts[i] = football.TopAttemptEntry{
			TopAttempt: row.ToDomain(),
			Player:     players[row.PlayerID],
			Team:       teams[row.TeamID],
		}
	}

	return attempts, nil
}

// SaveTopAttempts stores a season's attempts table in a single transaction;
// rows for IDs missing from player are skipped and existing rows are updated.
func (p Postgres) SaveTopAttempts(ctx context.Context, attempts []football.TopAttempt) error {
	if len(attempts) == 0 {
		return nil
	}

	filtered, err := filterKnownPlayers(ctx, p, attempts, func(a football.TopAttempt) uint { return a.PlayerID })
	if err != nil || len(filtered) == 0 {
		return err
	}

	rows := dedupeByKey(filtered, func(a football.TopAttempt) seasonPlayerKey {
		return seasonPlayerKey{seasonID: a.SeasonID, playerID: a.PlayerID}
	}, entity.NewSeasonTopAttempt)

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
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
				attempts_blocked = EXCLUDED.attempts_blocked`, rows)
	})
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

	playerIDs := make([]uint, len(rows))
	teamIDs := make([]uint, len(rows))

	for i, row := range rows {
		playerIDs[i] = row.PlayerID
		teamIDs[i] = row.TeamID
	}

	players, teams, err := p.hydratePlayersAndTeams(ctx, playerIDs, teamIDs)
	if err != nil {
		return nil, err
	}

	cards := make([]football.TopCardEntry, len(rows))
	for i, row := range rows {
		cards[i] = football.TopCardEntry{
			TopCard: row.ToDomain(),
			Player:  players[row.PlayerID],
			Team:    teams[row.TeamID],
		}
	}

	return cards, nil
}

// SaveTopCards stores a season's disciplinary cards table in a single
// transaction; rows for non-player IDs (such as booked coaches in 2026) are
// skipped so the player FK is never violated, and existing rows are updated.
func (p Postgres) SaveTopCards(ctx context.Context, cards []football.TopCard) error {
	if len(cards) == 0 {
		return nil
	}

	filtered, err := filterKnownPlayers(ctx, p, cards, func(c football.TopCard) uint { return c.PlayerID })
	if err != nil || len(filtered) == 0 {
		return err
	}

	rows := dedupeByKey(filtered, func(c football.TopCard) seasonPlayerKey {
		return seasonPlayerKey{seasonID: c.SeasonID, playerID: c.PlayerID}
	}, entity.NewSeasonTopCard)

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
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
				fouls_committed = EXCLUDED.fouls_committed, fouls_suffered = EXCLUDED.fouls_suffered`, rows)
	})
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

	playerIDs := make([]uint, len(rows))
	teamIDs := make([]uint, len(rows))

	for i, row := range rows {
		playerIDs[i] = row.PlayerID
		teamIDs[i] = row.TeamID
	}

	players, teams, err := p.hydratePlayersAndTeams(ctx, playerIDs, teamIDs)
	if err != nil {
		return nil, err
	}

	savers := make([]football.TopSaverEntry, len(rows))
	for i, row := range rows {
		savers[i] = football.TopSaverEntry{
			TopSaver: row.ToDomain(),
			Player:   players[row.PlayerID],
			Team:     teams[row.TeamID],
		}
	}

	return savers, nil
}

// SaveTopSavers stores a season's goalkeeper saves table in a single
// transaction; rows for IDs missing from player are skipped and existing rows
// are updated.
func (p Postgres) SaveTopSavers(ctx context.Context, savers []football.TopSaver) error {
	if len(savers) == 0 {
		return nil
	}

	filtered, err := filterKnownPlayers(ctx, p, savers, func(s football.TopSaver) uint { return s.PlayerID })
	if err != nil || len(filtered) == 0 {
		return err
	}

	rows := dedupeByKey(filtered, func(s football.TopSaver) seasonPlayerKey {
		return seasonPlayerKey{seasonID: s.SeasonID, playerID: s.PlayerID}
	}, entity.NewSeasonTopSaver)

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO season_top_saver (
				season_id, player_id, team_id, rank, matches_played, minutes_played, saves, saves_rate
			) VALUES (
				:season_id, :player_id, :team_id, :rank, :matches_played, :minutes_played, :saves, :saves_rate
			)
			ON CONFLICT (season_id, player_id) DO UPDATE SET
				team_id = EXCLUDED.team_id, rank = EXCLUDED.rank, matches_played = EXCLUDED.matches_played,
				minutes_played = EXCLUDED.minutes_played, saves = EXCLUDED.saves,
				saves_rate = EXCLUDED.saves_rate`, rows)
	})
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
