package entity

import (
	"database/sql"

	"fifa-dataset/pkg/football"
)

type (
	// MatchDetailsKey holds the match, competition, season, stage, group and
	// team columns shared by every per-team match detail table.
	MatchDetailsKey struct {
		MatchID       uint          `db:"match_id"`
		CompetitionID uint          `db:"competition_id"`
		SeasonID      uint          `db:"season_id"`
		StageID       uint          `db:"stage_id"`
		GroupID       sql.NullInt64 `db:"group_id"`
		TeamID        uint          `db:"team_id"`
	}
)

// NewMatchDetailsKey builds the key columns for one team's details of a match.
func NewMatchDetailsKey(mk football.MatchKey, teamID uint) MatchDetailsKey {
	return MatchDetailsKey{
		MatchID:       mk.MatchID,
		CompetitionID: mk.CompetitionID,
		SeasonID:      mk.SeasonID,
		StageID:       mk.StageID,
		GroupID:       nullUintPtr(mk.GroupID),
		TeamID:        teamID,
	}
}
