package usecase

import (
	"context"
	"errors"
	"fifa-dataset/pkg/football"
)

type (
	CityClient interface {
		GetCity(cityID uint) (football.City, error)
	}

	CityRepository interface {
		SaveCity(ctx context.Context, city football.City) error
	}

	StadiumClient interface {
		CityClient
		GetStadiumsBySeasonID(seasonID uint) ([]football.Stadium, error)
	}

	StadiumRepository interface {
		CityRepository
		SaveStadium(ctx context.Context, stadium football.Stadium) error
		GetStadiumByID(ctx context.Context, stadiumID uint) (football.Stadium, error)
	}

	FetchStadiums struct {
		c StadiumClient
		r StadiumRepository
		// Cities cache
		cc map[uint]bool
		// Stadiums cache
		sc map[uint]bool
	}
)

func NewFetchStadiums(c StadiumClient, r StadiumRepository) *FetchStadiums {
	return &FetchStadiums{
		c:  c,
		r:  r,
		cc: make(map[uint]bool),
		sc: make(map[uint]bool),
	}
}

func (uc *FetchStadiums) Execute(ctx context.Context, seasonID uint) error {
	stadiums, err := uc.c.GetStadiumsBySeasonID(seasonID)
	if err != nil {
		return err
	}

	for _, stadium := range stadiums {
		// Avoid saving the same stadium more than one time
		if _, ok := uc.sc[stadium.StadiumID]; ok {
			continue
		}

		// Avoid fetching city more them one time
		if _, ok := uc.cc[stadium.CityID]; !ok {
			city, err := uc.c.GetCity(stadium.CityID)
			if err != nil {
				return err
			}

			if err := uc.r.SaveCity(ctx, city); err != nil {
				return err
			}

			uc.cc[stadium.CityID] = true
		}

		if _, err := uc.r.GetStadiumByID(ctx, stadium.StadiumID); err == nil {
			uc.sc[stadium.StadiumID] = true
			continue
		} else if !errors.Is(err, football.ErrRecordNotFound) {
			return err
		}

		if err := uc.r.SaveStadium(ctx, stadium); err != nil {
			return err
		}

		uc.sc[stadium.StadiumID] = true
	}

	return nil
}
