package stadium

import (
	"context"
	"errors"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	// CityClient fetches cities from the FIFA API.
	CityClient interface {
		GetCity(ctx context.Context, cityID uint) (football.City, error)
	}

	// CityRepository saves and looks up cities.
	CityRepository interface {
		GetCityByID(ctx context.Context, cityID uint) (football.City, error)
		SaveCity(ctx context.Context, city football.City) error
	}

	// Client fetches the stadiums of a season, and their cities, from the FIFA API.
	Client interface {
		CityClient
		GetStadiumsBySeasonID(ctx context.Context, seasonID uint) ([]football.Stadium, error)
	}

	// Repository saves stadiums and saves/looks up their cities.
	Repository interface {
		CityRepository
		SaveStadiums(ctx context.Context, stadiums []football.Stadium) error
	}

	// EventPublisher announces that a season's stadiums have been fetched.
	EventPublisher interface {
		PublishStadiumsFetched(ctx context.Context, season football.Season) error
	}

	// FetchStadiums saves the stadiums of a season, and their cities, and announces
	// that it is done.
	FetchStadiums struct {
		c Client
		r Repository
		p EventPublisher
	}
)

// NewFetchStadiums wires a FetchStadiums from its client, repository and publisher.
func NewFetchStadiums(c Client, r Repository, p EventPublisher) *FetchStadiums {
	return &FetchStadiums{
		c: c,
		r: r,
		p: p,
	}
}

// Execute ensures each distinct city referenced by the season's stadiums is
// stored (checking the repository before calling FIFA), saves the stadiums in
// bulk, and publishes the stadiums-fetched event.
func (uc FetchStadiums) Execute(ctx context.Context, season football.Season) error {
	stadiums, err := uc.c.GetStadiumsBySeasonID(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	seenCities := make(map[uint]struct{}, len(stadiums))
	for _, s := range stadiums {
		if s.CityID == 0 {
			continue
		}

		if _, seen := seenCities[s.CityID]; seen {
			continue
		}

		seenCities[s.CityID] = struct{}{}

		if err := uc.fetchAndSaveCity(ctx, s.CityID); err != nil {
			return err
		}
	}

	if err := uc.r.SaveStadiums(ctx, stadiums); err != nil {
		return err
	}

	return uc.p.PublishStadiumsFetched(ctx, season)
}

func (uc FetchStadiums) fetchAndSaveCity(ctx context.Context, cityID uint) error {
	if _, err := uc.r.GetCityByID(ctx, cityID); err == nil {
		return nil
	} else if !errors.Is(err, apperr.ErrRecordNotFound) {
		return err
	}

	city, err := uc.c.GetCity(ctx, cityID)
	if err != nil {
		return err
	}

	return uc.r.SaveCity(ctx, city)
}
