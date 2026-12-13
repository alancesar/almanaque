package usecase

import (
	"context"
	"slices"

	"fifa-dataset/pkg/football"
)

type (
	// SeasonClient fetches seasons from the FIFA API.
	SeasonClient interface {
		GetSeason(ctx context.Context, seasonID uint) (football.Season, error)
	}

	// SeasonRepository saves seasons.
	SeasonRepository interface {
		SaveSeason(ctx context.Context, season football.Season) error
	}

	// SeasonEventPublisher announces that a season has been saved.
	SeasonEventPublisher interface {
		PublishSeasonSaved(ctx context.Context, season football.Season) error
	}

	// SeasonLister lists a competition's stored seasons with their champion and hosts.
	SeasonLister interface {
		ListSeasons(ctx context.Context, competitionID uint) ([]football.SeasonSummary, error)
	}

	// SeasonOverviewReader reads a season's stored overview.
	SeasonOverviewReader interface {
		GetSeasonOverview(ctx context.Context, seasonID uint) (football.SeasonOverview, error)
	}

	// KnockoutBracketReader reads a season's stored knockout rounds.
	KnockoutBracketReader interface {
		ListKnockoutStages(ctx context.Context, seasonID uint) ([]football.KnockoutStage, error)
	}

	// FetchSeason saves a season and announces it.
	FetchSeason struct {
		c SeasonClient
		r SeasonRepository
		p SeasonEventPublisher
	}

	// GetSeasonOverview reads a season's stored statistics, attendance and stages.
	GetSeasonOverview struct {
		r SeasonOverviewReader
	}

	// GetKnockoutBracket reads a season's stored knockout rounds, each with its
	// matches.
	GetKnockoutBracket struct {
		r KnockoutBracketReader
	}

	// HiddenSeasons lists the seasons the public API must not show.
	HiddenSeasons interface {
		Hidden(ctx context.Context) (map[uint]struct{}, error)
	}

	// ListSeasons lists a competition's visible seasons, newest first, each with
	// its champion and host countries.
	ListSeasons struct {
		r      SeasonLister
		hidden HiddenSeasons
	}
)

// NewFetchSeason wires a FetchSeason from its client, repository and publisher.
func NewFetchSeason(c SeasonClient, r SeasonRepository, p SeasonEventPublisher) *FetchSeason {
	return &FetchSeason{
		c: c,
		r: r,
		p: p,
	}
}

// NewGetSeasonOverview wires a GetSeasonOverview from its repository.
func NewGetSeasonOverview(r SeasonOverviewReader) *GetSeasonOverview {
	return &GetSeasonOverview{
		r: r,
	}
}

// NewGetKnockoutBracket wires a GetKnockoutBracket from its repository.
func NewGetKnockoutBracket(r KnockoutBracketReader) *GetKnockoutBracket {
	return &GetKnockoutBracket{
		r: r,
	}
}

// NewListSeasons wires a ListSeasons from its repository and the rule that
// hides seasons.
func NewListSeasons(r SeasonLister, hidden HiddenSeasons) *ListSeasons {
	return &ListSeasons{
		r:      r,
		hidden: hidden,
	}
}

// Execute fetches the season, saves it idempotently and publishes the
// season-saved event.
func (uc FetchSeason) Execute(ctx context.Context, seasonID uint) error {
	season, err := uc.c.GetSeason(ctx, seasonID)
	if err != nil {
		return err
	}

	return uc.Store(ctx, season)
}

// Store saves a season already fetched and announces it.
func (uc FetchSeason) Store(ctx context.Context, season football.Season) error {
	if err := uc.r.SaveSeason(ctx, season); err != nil {
		return err
	}

	// Published even when the season already existed, so a backfill re-run
	// re-drives the whole downstream chain (every consumer is idempotent).
	return uc.p.PublishSeasonSaved(ctx, season)
}

// Execute returns the competition's stored seasons that the public API shows,
// or an error wrapping football.ErrRecordNotFound when the competition is
// unknown.
func (uc ListSeasons) Execute(ctx context.Context, competitionID uint) ([]football.SeasonSummary, error) {
	seasons, err := uc.r.ListSeasons(ctx, competitionID)
	if err != nil {
		return nil, err
	}

	hidden, err := uc.hidden.Hidden(ctx)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(seasons, func(s football.SeasonSummary) bool {
		_, isHidden := hidden[s.SeasonID]
		return isHidden
	}), nil
}

// Execute returns the overview of the season, or an error wrapping
// football.ErrRecordNotFound when it is unknown.
func (uc GetSeasonOverview) Execute(ctx context.Context, seasonID uint) (football.SeasonOverview, error) {
	return uc.r.GetSeasonOverview(ctx, seasonID)
}

// Execute returns the season's knockout rounds in playing order.
func (uc GetKnockoutBracket) Execute(ctx context.Context, seasonID uint) ([]football.KnockoutStage, error) {
	return uc.r.ListKnockoutStages(ctx, seasonID)
}
