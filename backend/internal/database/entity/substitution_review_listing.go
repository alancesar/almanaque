package entity

import (
	"database/sql"

	"almanaque/pkg/football"
)

type (
	// SubstitutionReviewListing is a review row with the names the admin page
	// shows: the season, the match's teams and the known player.
	SubstitutionReviewListing struct {
		MatchID        uint           `db:"match_id"`
		SeasonID       uint           `db:"season_id"`
		SeasonName     string         `db:"season_name"`
		HomeTeamName   sql.NullString `db:"home_team_name"`
		AwayTeamName   sql.NullString `db:"away_team_name"`
		TeamID         uint           `db:"team_id"`
		TeamName       string         `db:"team_name"`
		Order          uint           `db:"sequence"`
		Minute         string         `db:"minute"`
		Period         string         `db:"period"`
		PlayerOffID    sql.NullInt64  `db:"player_off_id"`
		PlayerOffName  sql.NullString `db:"player_off_name"`
		PlayerOffShirt sql.NullInt64  `db:"player_off_shirt"`
		PlayerOffPos   sql.NullString `db:"player_off_position"`
		PlayerOnID     sql.NullInt64  `db:"player_on_id"`
		PlayerOnName   sql.NullString `db:"player_on_name"`
		PlayerOnShirt  sql.NullInt64  `db:"player_on_shirt"`
		PlayerOnPos    sql.NullString `db:"player_on_position"`
	}
)

// ToDomain maps the listing row and the candidates for its missing side to
// the domain review.
func (l SubstitutionReviewListing) ToDomain(candidates []ReviewCandidate) football.SubstitutionReview {
	review := football.SubstitutionReview{
		MatchID:      l.MatchID,
		SeasonID:     l.SeasonID,
		SeasonName:   l.SeasonName,
		HomeTeamName: l.HomeTeamName.String,
		AwayTeamName: l.AwayTeamName.String,
		TeamID:       l.TeamID,
		TeamName:     l.TeamName,
		Sequence:     l.Order,
		Minute:       l.Minute,
		Period:       l.Period,
		PlayerOff:    reviewPlayer(l.PlayerOffID, l.PlayerOffName, l.PlayerOffShirt, l.PlayerOffPos),
		PlayerOn:     reviewPlayer(l.PlayerOnID, l.PlayerOnName, l.PlayerOnShirt, l.PlayerOnPos),
		Candidates:   make([]football.ReviewPlayer, len(candidates)),
	}

	for i, candidate := range candidates {
		review.Candidates[i] = football.ReviewPlayer(candidate)
	}

	return review
}

func reviewPlayer(id sql.NullInt64, name sql.NullString, shirt sql.NullInt64, position sql.NullString) *football.ReviewPlayer {
	if !id.Valid {
		return nil
	}

	return &football.ReviewPlayer{
		PlayerID:    toUint(id.Int64),
		Name:        name.String,
		ShirtNumber: toUint(shirt.Int64),
		Position:    position.String,
	}
}
