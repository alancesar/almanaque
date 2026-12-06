package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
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

func (s Stage) TableName() string {
	return "stage"
}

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
