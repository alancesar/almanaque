package usecase

import (
	"context"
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
	}

	ConfederationRepository interface {
		SaveConfederation(ctx context.Context, confederation football.Confederation) error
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
		if err := uc.r.SaveCountry(ctx, country); err != nil {
			return err
		}
	}

	confederations, err := uc.c.GetConfederations()
	if err != nil {
		return err
	}

	for _, confederation := range confederations {
		if err := uc.r.SaveConfederation(ctx, confederation); err != nil {
			return err
		}
	}

	return err
}
