package usecase

import (
	"context"

	"fifa-dataset/pkg/football"
)

type (
	// StadiumSummaryReader reads the stadiums a season played at.
	StadiumSummaryReader interface {
		ListStadiumSummaries(ctx context.Context, seasonID uint) ([]football.StadiumSummary, error)
	}

	// ListStadiums reads the stadiums a season played at.
	ListStadiums struct {
		r StadiumSummaryReader
	}
)

// NewListStadiums wires a ListStadiums from its repository.
func NewListStadiums(r StadiumSummaryReader) *ListStadiums {
	return &ListStadiums{
		r: r,
	}
}

// Execute returns the stadiums of the season by name, with their matches and
// attendance.
func (uc ListStadiums) Execute(ctx context.Context, seasonID uint) ([]football.StadiumSummary, error) {
	return uc.r.ListStadiumSummaries(ctx, seasonID)
}
