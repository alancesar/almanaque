package season

import (
	"context"
	"slices"

	"almanaque/pkg/football"
)

type (
	// Client fetches seasons from the FIFA API.
	Client interface {
		GetSeason(ctx context.Context, seasonID uint) (football.Season, error)
	}

	// Repository saves seasons.
	Repository interface {
		SaveSeason(ctx context.Context, season football.Season) error
	}

	// EventPublisher announces that a season has been saved.
	EventPublisher interface {
		PublishSeasonSaved(ctx context.Context, season football.Season) error
	}

	// Lister lists a competition's stored seasons with their champion and hosts.
	Lister interface {
		ListSeasons(ctx context.Context, competitionID uint) ([]football.SeasonSummary, error)
	}

	// OverviewReader reads a season's stored overview.
	OverviewReader interface {
		GetSeasonOverview(ctx context.Context, seasonID uint) (football.SeasonOverview, error)
	}

	// KnockoutBracketReader reads a season's stored knockout rounds.
	KnockoutBracketReader interface {
		ListKnockoutStages(ctx context.Context, seasonID uint) ([]football.KnockoutStage, error)
	}

	// HiddenSeasons lists the seasons the public API must not show.
	HiddenSeasons interface {
		Hidden(ctx context.Context) (map[uint]struct{}, error)
	}

	// FetchSeason saves a season and announces it.
	FetchSeason struct {
		c Client
		r Repository
		p EventPublisher
	}

	// GetSeasonOverview reads a season's stored statistics, attendance and stages.
	GetSeasonOverview struct {
		r OverviewReader
	}

	// GetKnockoutBracket reads a season's stored knockout rounds, each with its
	// matches.
	GetKnockoutBracket struct {
		r KnockoutBracketReader
	}

	// ListSeasons lists a competition's visible seasons, newest first, each with
	// its champion and host countries.
	ListSeasons struct {
		r      Lister
		hidden HiddenSeasons
	}
)

// NewFetchSeason wires a FetchSeason from its client, repository and publisher.
func NewFetchSeason(c Client, r Repository, p EventPublisher) *FetchSeason {
	return &FetchSeason{
		c: c,
		r: r,
		p: p,
	}
}

// NewGetSeasonOverview wires a GetSeasonOverview from its repository.
func NewGetSeasonOverview(r OverviewReader) *GetSeasonOverview {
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
func NewListSeasons(r Lister, hidden HiddenSeasons) *ListSeasons {
	return &ListSeasons{
		r:      r,
		hidden: hidden,
	}
}

// Execute fetches the season, saves it idempotently and publishes the
// season-saved event.
func (uc FetchSeason) Execute(ctx context.Context, seasonID uint) error {
	s, err := uc.c.GetSeason(ctx, seasonID)
	if err != nil {
		return err
	}

	return uc.Store(ctx, s)
}

// Store saves a season already fetched and announces it.
func (uc FetchSeason) Store(ctx context.Context, s football.Season) error {
	if err := uc.r.SaveSeason(ctx, s); err != nil {
		return err
	}

	// Published even when the season already existed, so a backfill re-run
	// re-drives the whole downstream chain (every consumer is idempotent).
	return uc.p.PublishSeasonSaved(ctx, s)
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
