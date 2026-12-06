package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	Group struct {
		GroupID       uint      `db:"group_id"`
		SeasonID      uint      `db:"season_id"`
		CompetitionID uint      `db:"competition_id"`
		StageID       uint      `db:"stage_id"`
		Name          string    `db:"name"`
		StartDate     time.Time `db:"start_date"`
		EndDate       time.Time `db:"end_date"`
		Order         uint      `db:"order"`
		CreatedAt     time.Time `db:"created_at"`
		UpdatedAt     time.Time `db:"updated_at"`
	}
)

func NewGroup(g football.Group) Group {
	return Group{
		GroupID:       g.GroupID,
		SeasonID:      g.SeasonID,
		CompetitionID: g.CompetitionID,
		StageID:       g.StageID,
		Name:          g.Name,
		StartDate:     g.StartDate,
		EndDate:       g.EndDate,
		Order:         g.Order,
	}
}

func (g Group) TableName() string {
	return "group"
}

func (g Group) ToDomain() football.Group {
	return football.Group{
		GroupID:       g.GroupID,
		SeasonID:      g.SeasonID,
		CompetitionID: g.CompetitionID,
		StageID:       g.StageID,
		Name:          g.Name,
		StartDate:     g.StartDate,
		EndDate:       g.EndDate,
		Order:         g.Order,
	}
}
