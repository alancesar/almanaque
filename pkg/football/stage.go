package football

import (
	"time"
)

const (
	Knockout   StageType = 0
	GroupStage StageType = 1
)

type (
	StageType uint

	Stage struct {
		StageID       uint      `json:"stage_id"`
		SeasonID      uint      `json:"season_id"`
		CompetitionID uint      `json:"competition_id"`
		Name          string    `json:"name"`
		StartDate     time.Time `json:"start_date"`
		EndDate       time.Time `json:"end_date"`
		Type          StageType `json:"type"`
		Order         uint      `json:"order"`
	}

	Group struct {
		GroupID       uint      `json:"group_id"`
		SeasonID      uint      `json:"season_id"`
		CompetitionID uint      `json:"competition_id"`
		StageID       uint      `json:"stage_id"`
		Name          string    `json:"name"`
		StartDate     time.Time `json:"start_date"`
		EndDate       time.Time `json:"end_date"`
		Order         uint      `json:"order"`
	}
)

func (s StageType) String() string {
	switch s {
	case Knockout:
		return "Knockout"
	case GroupStage:
		return "GroupStage"
	default:
		return "Unknown"
	}
}
