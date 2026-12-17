package database

import (
	"context"
	"errors"
	"fmt"

	"almanaque/internal/database/entity"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

// GetMatchTimeline returns the penalties, in kick order, and the assists of a
// match, or an error wrapping apperr.ErrRecordNotFound when the match is
// unknown. A match with neither is not an error: it comes back with empty
// slices.
func (p Postgres) GetMatchTimeline(ctx context.Context, matchID uint) (football.MatchTimeline, error) {
	match, err := p.GetMatchByID(ctx, matchID)
	if err != nil {
		if errors.Is(err, apperr.ErrRecordNotFound) {
			return football.MatchTimeline{}, fmt.Errorf("%w: match_id %d", apperr.ErrRecordNotFound, matchID)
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
