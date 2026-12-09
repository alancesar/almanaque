package entity

import (
	"database/sql"
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// Stage is the database row of the stage table.
	Stage struct {
		StageID       uint         `db:"stage_id"`
		SeasonID      uint         `db:"season_id"`
		CompetitionID uint         `db:"competition_id"`
		Name          string       `db:"name"`
		StartDate     sql.NullTime `db:"start_date"`
		EndDate       sql.NullTime `db:"end_date"`
		Type          string       `db:"type"`
		Order         uint         `db:"order"`
		CreatedAt     time.Time    `db:"created_at"`
		UpdatedAt     time.Time    `db:"updated_at"`
	}
)

// NewStage maps the domain stage to its database row.
func NewStage(s football.Stage) Stage {
	return Stage{
		StageID:       s.StageID,
		SeasonID:      s.SeasonID,
		CompetitionID: s.CompetitionID,
		Name:          s.Name,
		StartDate:     nullTime(s.StartDate),
		EndDate:       nullTime(s.EndDate),
		Type:          s.Type.String(),
		Order:         s.Order,
	}
}

// ToDomain maps the database row back to its domain entity.
func (s Stage) ToDomain() football.Stage {
	return football.Stage{
		StageID:       s.StageID,
		SeasonID:      s.SeasonID,
		Name:          s.Name,
		CompetitionID: s.CompetitionID,
		StartDate:     s.StartDate.Time,
		EndDate:       s.EndDate.Time,
		Type:          football.ParseStageType(s.Type),
		Order:         s.Order,
	}
}
