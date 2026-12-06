package entity

import "fifa-dataset/pkg/football"

type (
	MatchDetailsKey struct {
		MatchID       uint  `db:"match_id"`
		CompetitionID uint  `db:"competition_id"`
		SeasonID      uint  `db:"season_id"`
		StageID       uint  `db:"stage_id"`
		GroupID       *uint `db:"group_id"`
		TeamID        uint  `db:"team_id"`
	}
)

func NewMatchDetailsKey(mk football.MatchKey, teamID uint) MatchDetailsKey {
	return MatchDetailsKey{
		MatchID:       mk.MatchID,
		CompetitionID: mk.CompetitionID,
		SeasonID:      mk.SeasonID,
		StageID:       mk.StageID,
		GroupID:       mk.GroupID,
		TeamID:        teamID,
	}
}
