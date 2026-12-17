package entity

import (
	"time"

	"almanaque/pkg/football"
	"almanaque/pkg/job"
)

type (
	// GenderRanking is the latest publication stored for a gender and how many
	// teams it holds.
	GenderRanking struct {
		Gender      uint      `db:"gender"`
		Teams       uint      `db:"teams"`
		PublishedAt time.Time `db:"published_at"`
	}
)

// ToDomain maps the row to its domain entity.
func (g GenderRanking) ToDomain() job.GenderRanking {
	return job.GenderRanking{Gender: football.Gender(g.Gender), Teams: g.Teams, PublishedAt: g.PublishedAt}
}
