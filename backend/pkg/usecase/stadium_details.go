package usecase

import (
	"context"

	"fifa-dataset/pkg/football"
)

type (
	// StadiumDetailsReader reads a stadium with its matches and seasons.
	StadiumDetailsReader interface {
		GetStadiumDetails(ctx context.Context, stadiumID uint) (football.StadiumDetails, error)
	}

	// GetStadium reads a stadium with every season that played at it.
	GetStadium struct {
		r StadiumDetailsReader
	}
)

// NewGetStadium wires a GetStadium from its repository.
func NewGetStadium(r StadiumDetailsReader) *GetStadium {
	return &GetStadium{
		r: r,
	}
}

// Execute returns the stadium, its attendance totals and the seasons it
// hosted, or an error wrapping football.ErrRecordNotFound.
func (uc GetStadium) Execute(ctx context.Context, stadiumID uint) (football.StadiumDetails, error) {
	return uc.r.GetStadiumDetails(ctx, stadiumID)
}
