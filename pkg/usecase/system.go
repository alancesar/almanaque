package usecase

import (
	"context"
	"errors"

	"fifa-dataset/pkg/football"
)

type (
	CountryClient interface {
		GetCountries() ([]football.Country, error)
	}

	ConfederationClient interface {
		GetConfederations() ([]football.Confederation, error)
	}

	CountryRepository interface {
		SaveCountry(ctx context.Context, country football.Country) error
		GetCountryByCode(ctx context.Context, code string) (football.Country, error)
	}

	ConfederationRepository interface {
		SaveConfederation(ctx context.Context, confederation football.Confederation) error
		GetConfederationByCode(ctx context.Context, code string) (football.Confederation, error)
	}

	SystemClient interface {
		CountryClient
		ConfederationClient
	}

	SystemRepository interface {
		CountryRepository
		ConfederationRepository
	}

	SystemSetup struct {
		c SystemClient
		r SystemRepository
	}
)

func NewSystemSetup(c SystemClient, r SystemRepository) *SystemSetup {
	return &SystemSetup{
		c: c,
		r: r,
	}
}

func (uc SystemSetup) Execute(ctx context.Context) error {
	countries, err := uc.c.GetCountries()
	if err != nil {
		return err
	}

	for _, country := range countries {
		if _, err := uc.r.GetCountryByCode(ctx, country.CountryCode); err == nil {
			continue
		} else if !errors.Is(err, football.ErrRecordNotFound) {
			return err
		}

		if err := uc.r.SaveCountry(ctx, country); err != nil {
			return err
		}
	}

	confederations, err := uc.c.GetConfederations()
	if err != nil {
		return err
	}

	for _, confederation := range confederations {
		if _, err := uc.r.GetConfederationByCode(ctx, confederation.ConfederationCode); err == nil {
			continue
		} else if !errors.Is(err, football.ErrRecordNotFound) {
			return err
		}

		if err := uc.r.SaveConfederation(ctx, confederation); err != nil {
			return err
		}
	}

	return err
}
