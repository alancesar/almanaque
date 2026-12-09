package usecase

import (
	"context"

	"fifa-dataset/pkg/football"
)

type (
	// CountryClient fetches countries from the FIFA API.
	CountryClient interface {
		GetCountries(ctx context.Context) ([]football.Country, error)
	}

	// ConfederationClient fetches confederations from the FIFA API.
	ConfederationClient interface {
		GetConfederations(ctx context.Context) ([]football.Confederation, error)
	}

	// CountryRepository saves countries.
	CountryRepository interface {
		SaveCountries(ctx context.Context, countries []football.Country) error
	}

	// ConfederationRepository saves confederations.
	ConfederationRepository interface {
		SaveConfederations(ctx context.Context, confederations []football.Confederation) error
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

// Execute saves the countries and confederations in bulk; rows already stored
// are left untouched by the repository.
func (uc SystemSetup) Execute(ctx context.Context) error {
	countries, err := uc.c.GetCountries(ctx)
	if err != nil {
		return err
	}

	if err := uc.r.SaveCountries(ctx, countries); err != nil {
		return err
	}

	confederations, err := uc.c.GetConfederations(ctx)
	if err != nil {
		return err
	}

	return uc.r.SaveConfederations(ctx, confederations)
}
