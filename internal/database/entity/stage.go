package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// Stage is the database row of the stage table.
	Stage struct {
		StageID       uint      `db:"stage_id"`
		SeasonID      uint      `db:"season_id"`
		CompetitionID uint      `db:"competition_id"`
		Name          string    `db:"name"`
		StartDate     time.Time `db:"start_date"`
		EndDate       time.Time `db:"end_date"`
		Type          string    `db:"type"`
		Order         uint      `db:"order"`
		CreatedAt     time.Time `db:"created_at"`
		UpdatedAt     time.Time `db:"updated_at"`
	}
)

// NewStage maps the domain stage to its database row.
func NewStage(s football.Stage) Stage {
	return Stage{
		StageID:       s.StageID,
		SeasonID:      s.SeasonID,
		CompetitionID: s.CompetitionID,
		Name:          s.Name,
		StartDate:     s.StartDate,
		EndDate:       s.EndDate,
		Type:          s.Type.String(),
		Order:         s.Order,
	}
}

// TableName returns the name of the table the row is stored in.
func (s Stage) TableName() string {
	return "stage"
}

// ToDomain maps the database row back to its domain entity.
func (s Stage) ToDomain() football.Stage {
	return football.Stage{
		StageID:       s.StageID,
		SeasonID:      s.SeasonID,
		Name:          s.Name,
		CompetitionID: s.CompetitionID,
		StartDate:     s.StartDate,
		EndDate:       s.EndDate,
		Type:          football.ParseStageType(s.Type),
		Order:         s.Order,
	}
}
