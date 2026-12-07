package football

import (
	"time"
)

// StageType values. Numbering and names follow FIFA's swagger spec exactly
// (docs/swagger_v1.json, Stage.Type).
const (
	Knockout         StageType = 0
	GroupStage       StageType = 1
	League           StageType = 2
	UnknownStageType StageType = 3
)

type (
	// StageType is a stage's format. FIFA's 0 is Knockout — a real,
	// meaningful zero, so an absent Type reads as a knockout stage.
	//
	// A World Cup season only ever uses Knockout and GroupStage; League is for
	// competitions played as a table rather than a bracket.
	StageType uint

	// Stage is a phase of a Season: "First Stage", "Round of 32", "Final".
	// A Group belongs to a stage, and every Match names the stage it was
	// played in.
	Stage struct {
		StageID       uint   `json:"stage_id"`
		SeasonID      uint   `json:"season_id"`
		CompetitionID uint   `json:"competition_id"`
		Name          string `json:"name"`
		// StartDate and EndDate bound the stage. A single-match stage like the
		// final has them on the same day.
		StartDate time.Time `json:"start_date"`
		EndDate   time.Time `json:"end_date"`
		Type      StageType `json:"type"`
		// Order sorts a season's stages, lowest first: the 2026 World Cup runs
		// from 1 ("First Stage") to 7 ("Final"). GetStagesBySeasonID returns
		// them in the reverse of this order, so sort before displaying.
		Order uint `json:"order"`
	}

	// Group is a pool within a Stage — "Group A" and its peers under the 2026
	// World Cup's "First Stage". Knockout stages have no groups, and a Match
	// outside a group carries a nil GroupID.
	Group struct {
		GroupID       uint   `json:"group_id"`
		SeasonID      uint   `json:"season_id"`
		CompetitionID uint   `json:"competition_id"`
		StageID       uint   `json:"stage_id"`
		Name          string `json:"name"`
		// StartDate and EndDate bound the group's fixtures.
		StartDate time.Time `json:"start_date"`
		EndDate   time.Time `json:"end_date"`
		// Order sorts the groups within their stage, lowest first: Group A is
		// 1, Group B is 2.
		Order uint `json:"order"`
	}
)

func (s StageType) String() string {
	switch s {
	case Knockout:
		return "Knockout"
	case GroupStage:
		return "GroupStage"
	case League:
		return "League"
	default:
		return "Unknown"
	}
}

// ParseStageType is the inverse of StageType.String: it maps FIFA's name for a value back to the
// StageType, returning UnknownStageType for a name it does not recognise.
func ParseStageType(s string) StageType {
	switch s {
	case "Knockout":
		return Knockout
	case "GroupStage":
		return GroupStage
	case "League":
		return League
	default:
		return UnknownStageType
	}
}
