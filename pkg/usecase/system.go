package usecase

import (
	"context"
	"errors"

	"fifa-dataset/pkg/football"
)

type (
	// CountryClient fetches countries from the FIFA API.
	CountryClient interface {
		GetCountries() ([]football.Country, error)
	}

	// ConfederationClient fetches confederations from the FIFA API.
	ConfederationClient interface {
		GetConfederations() ([]football.Confederation, error)
	}

	// CountryRepository saves and looks up countries.
	CountryRepository interface {
		SaveCountry(ctx context.Context, country football.Country) error
		GetCountryByCode(ctx context.Context, code string) (football.Country, error)
	}

	// ConfederationRepository saves and looks up confederations.
	ConfederationRepository interface {
		SaveConfederation(ctx context.Context, confederation football.Confederation) error
		GetConfederationByCode(ctx context.Context, code string) (football.Confederation, error)
	}

	// SystemClient is everything SystemSetup needs from the FIFA API.
	SystemClient interface {
		CountryClient
		ConfederationClient
	}

	// SystemRepository is everything SystemSetup needs to persist.
	SystemRepository interface {
		CountryRepository
		ConfederationRepository
	}

	// SystemSetup loads the countries and confederations every other entity's foreign
	// keys hang off.
	SystemSetup struct {
		c SystemClient
		r SystemRepository
	}
)

// NewSystemSetup wires a SystemSetup from its client and repository.
func NewSystemSetup(c SystemClient, r SystemRepository) *SystemSetup {
	return &SystemSetup{
		c: c,
		r: r,
	}
}

// Execute saves the countries and confederations that are not stored yet.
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
