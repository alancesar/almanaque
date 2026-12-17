package stadium

import (
	"context"

	"almanaque/pkg/football"
)

type (
	// DetailsReader reads a stadium with its matches and seasons.
	DetailsReader interface {
		GetStadiumDetails(ctx context.Context, stadiumID uint) (football.StadiumDetails, error)
	}

	// GetStadium reads a stadium with every season that played at it.
	GetStadium struct {
		r DetailsReader
	}
)

// NewGetStadium wires a GetStadium from its repository.
func NewGetStadium(r DetailsReader) *GetStadium {
	return &GetStadium{
		r: r,
	}
}

// Execute returns the stadium, its attendance totals and the seasons it
// hosted, or an error wrapping football.ErrRecordNotFound.
func (uc GetStadium) Execute(ctx context.Context, stadiumID uint) (football.StadiumDetails, error) {
	return uc.r.GetStadiumDetails(ctx, stadiumID)
}
