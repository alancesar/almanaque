package database

import (
	"context"

	"fifa-dataset/internal/database/entity"
	"fifa-dataset/pkg/football"

	"github.com/jmoiron/sqlx"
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

// sameGroup reports whether a standing row belongs to the group already
// started in the result: both without a group, or the same group.
func sameGroup(group football.Group, row entity.Standing) bool {
	groupID, ok := nullID(row.GroupID)
	if !ok {
		return group.GroupID == 0
	}

	return group.GroupID == groupID
}
