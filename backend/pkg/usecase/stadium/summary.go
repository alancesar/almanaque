package stadium

import (
	"context"

	"almanaque/pkg/football"
)

type (
	// SummaryReader reads the stadiums a season played at.
	SummaryReader interface {
		ListStadiumSummaries(ctx context.Context, seasonID uint) ([]football.StadiumSummary, error)
	}

	// ListStadiums reads the stadiums a season played at.
	ListStadiums struct {
		r SummaryReader
	}
)

// NewListStadiums wires a ListStadiums from its repository.
func NewListStadiums(r SummaryReader) *ListStadiums {
	return &ListStadiums{
		r: r,
	}
}

// Execute returns the stadiums of the season by name, with their matches and
// attendance.
func (uc ListStadiums) Execute(ctx context.Context, seasonID uint) ([]football.StadiumSummary, error) {
	return uc.r.ListStadiumSummaries(ctx, seasonID)
}
