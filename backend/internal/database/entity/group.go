package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// Group is the database row of the group table.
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

// NewGroup maps the domain group to its database row.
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

// TableName returns the name of the table the row is stored in.
func (g Group) TableName() string {
	return "group"
}

// ToDomain maps the database row back to its domain entity.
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
