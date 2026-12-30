package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"almanaque/internal/database/entity"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
	"almanaque/pkg/job"

	"github.com/jmoiron/sqlx"
)

const (
	// reviewCandidatesQuery lists the squad players that can fill a review's
	// missing side: $1 match, $2 team, $3 the player who came on when true (a
	// bench player no other substitution used) or the player who went off when
	// false (anyone no other substitution took off), $4 the review's known
	// player, who is never the other half of the same substitution.
	reviewCandidatesQuery = `
		SELECT mp.player_id, COALESCE(pm.name, p.name) AS name, mp.shirt_number, mp."position" AS position
		FROM match_player mp
		JOIN player p ON p.player_id = mp.player_id
		LEFT JOIN player_metadata pm ON pm.player_id = p.player_id
		WHERE mp.match_id = $1 AND mp.team_id = $2
		  AND ($3 = false OR mp.status = 'Sub')
		  AND mp.player_id <> $4
		  AND NOT EXISTS (
			SELECT 1 FROM match_substitution ms
			WHERE ms.match_id = mp.match_id AND ms.team_id = mp.team_id
			  AND CASE WHEN $3 THEN ms.player_on_id ELSE ms.player_off_id END = mp.player_id)
		  AND NOT EXISTS (
			SELECT 1 FROM match_substitution_review r
			WHERE r.match_id = mp.match_id AND r.team_id = mp.team_id
			  AND CASE WHEN $3 THEN r.player_on_id ELSE r.player_off_id END = mp.player_id)
		ORDER BY mp.shirt_number, COALESCE(pm.name, p.name)`
)

// ListSubstitutionReviews returns the substitutions waiting for the admin to
// name a player, oldest edition first, each with the squad players that can
// fill its missing side.
func (p Postgres) ListSubstitutionReviews(ctx context.Context) ([]job.SubstitutionReview, error) {
	var rows []entity.SubstitutionReviewListing
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT r.match_id, r.season_id, s.name AS season_name,
		       ht.name AS home_team_name, at.name AS away_team_name,
		       r.team_id, t.name AS team_name, r.sequence, r.minute, r.period,
		       r.player_off_id, COALESCE(pmoff.name, poff.name) AS player_off_name,
		       moff.shirt_number AS player_off_shirt, moff."position" AS player_off_position,
		       r.player_on_id, COALESCE(pmon.name, pon.name) AS player_on_name,
		       mon.shirt_number AS player_on_shirt, mon."position" AS player_on_position
		FROM match_substitution_review r
		JOIN match m ON m.match_id = r.match_id
		JOIN season s ON s.season_id = r.season_id
		JOIN team t ON t.team_id = r.team_id
		LEFT JOIN team ht ON ht.team_id = m.home_team_id
		LEFT JOIN team at ON at.team_id = m.away_team_id
		LEFT JOIN player poff ON poff.player_id = r.player_off_id
		LEFT JOIN player_metadata pmoff ON pmoff.player_id = r.player_off_id
		LEFT JOIN match_player moff ON moff.match_id = r.match_id AND moff.team_id = r.team_id
		  AND moff.player_id = r.player_off_id
		LEFT JOIN player pon ON pon.player_id = r.player_on_id
		LEFT JOIN player_metadata pmon ON pmon.player_id = r.player_on_id
		LEFT JOIN match_player mon ON mon.match_id = r.match_id AND mon.team_id = r.team_id
		  AND mon.player_id = r.player_on_id
		ORDER BY r.season_id, r.match_id, r.team_id, r.sequence`); err != nil {
		return nil, err
	}

	reviews := make([]job.SubstitutionReview, len(rows))

	for i, row := range rows {
		candidates, err := p.reviewCandidates(ctx, p.db, row.MatchID, row.TeamID, !row.PlayerOnID.Valid, knownPlayerID(row.PlayerOffID, row.PlayerOnID))
		if err != nil {
			return nil, err
		}

		reviews[i] = row.ToDomain(candidates)
	}

	return reviews, nil
}

// ResolveSubstitutionReview names playerID as the missing player of the review
// identified by matchID, teamID and sequence and moves it to the stored
// substitutions. A review that does not exist returns apperr.ErrRecordNotFound;
// a player outside its candidates returns an error wrapping
// apperr.ErrInvalidInput.
func (p Postgres) ResolveSubstitutionReview(ctx context.Context, matchID, teamID, sequence, playerID uint) error {
	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		var review entity.MatchSubstitutionReview

		err := tx.GetContext(ctx, &review, `
			SELECT match_id, competition_id, season_id, stage_id, group_id, team_id, sequence,
			       player_off_id, player_on_id, minute, period, reason, substitute_position,
			       created_at, updated_at
			FROM match_substitution_review
			WHERE match_id = $1 AND team_id = $2 AND sequence = $3
			FOR UPDATE`, matchID, teamID, sequence)
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.ErrRecordNotFound
		}

		if err != nil {
			return err
		}

		missingOn := !review.PlayerOnID.Valid

		candidates, err := p.reviewCandidates(ctx, tx, matchID, teamID, missingOn, knownPlayerID(review.PlayerOffID, review.PlayerOnID))
		if err != nil {
			return err
		}

		if !hasCandidate(candidates, playerID) {
			return fmt.Errorf("%w: player %d is not a candidate for this substitution", apperr.ErrInvalidInput, playerID)
		}

		substitution := entity.MatchSubstitution{
			MatchDetailsKey:    review.MatchDetailsKey,
			Order:              review.Order,
			PlayerOffID:        idOrZero(review.PlayerOffID),
			PlayerOnID:         idOrZero(review.PlayerOnID),
			Minute:             review.Minute,
			Period:             review.Period,
			Reason:             review.Reason,
			SubstitutePosition: review.SubstitutePosition,
		}

		if missingOn {
			substitution.PlayerOnID = playerID
		} else {
			substitution.PlayerOffID = playerID
		}

		if err := p.saveMatchSubstitutions(ctx, tx, []entity.MatchSubstitution{substitution}); err != nil {
			return err
		}

		_, err = tx.ExecContext(ctx, `
			DELETE FROM match_substitution_review
			WHERE match_id = $1 AND team_id = $2 AND sequence = $3`, matchID, teamID, sequence)

		return err
	})
}

// saveSubstitutions stores a team's substitutions: the complete ones as
// substitutions, the ones FIFA sent without a player in the review table. A
// substitution already stored (an earlier review the admin resolved) is not
// sent back to review, and a complete one clears a review waiting on its key.
func (p Postgres) saveSubstitutions(ctx context.Context, tx *sqlx.Tx, key entity.MatchDetailsKey, substitutions []football.MatchSubstitutionDetails) error {
	complete := make([]entity.MatchSubstitution, 0, len(substitutions))
	incomplete := make([]football.MatchSubstitutionDetails, 0)

	for _, s := range substitutions {
		if s.Complete() {
			complete = append(complete, entity.NewMatchSubstitution(key, s))
		} else {
			incomplete = append(incomplete, s)
		}
	}

	if err := p.saveMatchSubstitutions(ctx, tx, complete); err != nil {
		return err
	}

	if err := p.clearSubstitutionReviews(ctx, tx, key, complete); err != nil {
		return err
	}

	return p.saveSubstitutionReviews(ctx, tx, key, incomplete)
}

func (p Postgres) clearSubstitutionReviews(ctx context.Context, tx *sqlx.Tx, key entity.MatchDetailsKey, complete []entity.MatchSubstitution) error {
	if len(complete) == 0 {
		return nil
	}

	sequences := make([]uint, len(complete))
	for i, s := range complete {
		sequences[i] = s.Order
	}

	query, args, err := sqlx.In(`
		DELETE FROM match_substitution_review
		WHERE match_id = ? AND team_id = ? AND sequence IN (?)`, key.MatchID, key.TeamID, sequences)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, tx.Rebind(query), args...)

	return err
}

func (p Postgres) saveSubstitutionReviews(ctx context.Context, tx *sqlx.Tx, key entity.MatchDetailsKey, incomplete []football.MatchSubstitutionDetails) error {
	if len(incomplete) == 0 {
		return nil
	}

	var stored []uint
	if err := tx.SelectContext(ctx, &stored, `
		SELECT sequence FROM match_substitution WHERE match_id = $1 AND team_id = $2`,
		key.MatchID, key.TeamID); err != nil {
		return err
	}

	rows := make([]entity.MatchSubstitutionReview, 0, len(incomplete))

	for _, s := range incomplete {
		if !slices.Contains(stored, s.Order) {
			rows = append(rows, entity.NewMatchSubstitutionReview(key, s))
		}
	}

	return execBatch(ctx, tx, `
		INSERT INTO match_substitution_review (
			match_id, competition_id, season_id, stage_id, group_id, team_id, sequence,
			player_off_id, player_on_id, minute, period, reason, substitute_position,
			created_at, updated_at
		) VALUES (
			:match_id, :competition_id, :season_id, :stage_id, :group_id, :team_id, :sequence,
			:player_off_id, :player_on_id, :minute, :period, :reason, :substitute_position,
			now(), now()
		)
		ON CONFLICT (match_id, team_id, sequence) DO UPDATE SET
			competition_id = EXCLUDED.competition_id, season_id = EXCLUDED.season_id,
			stage_id = EXCLUDED.stage_id, group_id = EXCLUDED.group_id,
			player_off_id = EXCLUDED.player_off_id, player_on_id = EXCLUDED.player_on_id,
			minute = EXCLUDED.minute, period = EXCLUDED.period, reason = EXCLUDED.reason,
			substitute_position = EXCLUDED.substitute_position, updated_at = now()`, rows)
}

func (p Postgres) reviewCandidates(
	ctx context.Context, q sqlx.QueryerContext, matchID, teamID uint, missingOn bool, knownID uint,
) ([]entity.ReviewCandidate, error) {
	var candidates []entity.ReviewCandidate
	if err := sqlx.SelectContext(ctx, q, &candidates, reviewCandidatesQuery, matchID, teamID, missingOn, knownID); err != nil {
		return nil, err
	}

	return candidates, nil
}

// knownPlayerID is the ID of the side of a review FIFA did send.
func knownPlayerID(off, on sql.NullInt64) uint {
	if off.Valid {
		return idOrZero(off)
	}

	return idOrZero(on)
}

func idOrZero(v sql.NullInt64) uint {
	id, _ := nullID(v)

	return id
}

func hasCandidate(candidates []entity.ReviewCandidate, playerID uint) bool {
	return slices.ContainsFunc(candidates, func(c entity.ReviewCandidate) bool { return c.PlayerID == playerID })
}
