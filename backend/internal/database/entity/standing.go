package entity

import (
	"database/sql"

	"fifa-dataset/pkg/football"
)

type (
	// Standing is the database row of the standing table.
	Standing struct {
		SeasonID            uint          `db:"season_id"`
		CompetitionID       uint          `db:"competition_id"`
		StageID             uint          `db:"stage_id"`
		GroupID             sql.NullInt64 `db:"group_id"`
		TeamID              uint          `db:"team_id"`
		Position            uint          `db:"position"`
		Played              uint          `db:"played"`
		Won                 uint          `db:"won"`
		Drawn               uint          `db:"drawn"`
		Lost                uint          `db:"lost"`
		GoalsFor            uint          `db:"goals_for"`
		GoalsAgainst        uint          `db:"goals_against"`
		GoalDifference      int           `db:"goal_difference"`
		Points              uint          `db:"points"`
		QualificationStatus string        `db:"qualification_status"`
		FairPlayCoefficient float64       `db:"fair_play_coefficient"`
		TeamConductScore    int           `db:"team_conduct_score"`
	}
)

// NewStanding maps the domain standing to its database row.
func NewStanding(s football.Standing) Standing {
	return Standing{
		SeasonID:            s.SeasonID,
		CompetitionID:       s.CompetitionID,
		StageID:             s.StageID,
		GroupID:             nullUintPtr(s.GroupID),
		TeamID:              s.TeamID,
		Position:            s.Position,
		Played:              s.Played,
		Won:                 s.Won,
		Drawn:               s.Drawn,
		Lost:                s.Lost,
		GoalsFor:            s.GoalsFor,
		GoalsAgainst:        s.GoalsAgainst,
		GoalDifference:      s.GoalDifference,
		Points:              s.Points,
		QualificationStatus: s.QualificationStatus,
		FairPlayCoefficient: s.FairPlayCoefficient,
		TeamConductScore:    s.TeamConductScore,
	}
}

// ToDomain maps the database row back to its domain entity.
func (s Standing) ToDomain() football.Standing {
	return football.Standing{
		SeasonID:            s.SeasonID,
		CompetitionID:       s.CompetitionID,
		StageID:             s.StageID,
		GroupID:             uintPtr(s.GroupID),
		TeamID:              s.TeamID,
		Position:            s.Position,
		Played:              s.Played,
		Won:                 s.Won,
		Drawn:               s.Drawn,
		Lost:                s.Lost,
		GoalsFor:            s.GoalsFor,
		GoalsAgainst:        s.GoalsAgainst,
		GoalDifference:      s.GoalDifference,
		Points:              s.Points,
		QualificationStatus: s.QualificationStatus,
		FairPlayCoefficient: s.FairPlayCoefficient,
		TeamConductScore:    s.TeamConductScore,
	}
}
