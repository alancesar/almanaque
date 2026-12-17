package stats

import (
	"context"

	"almanaque/pkg/football"
)

type (
	// TopCardClient fetches a season's disciplinary cards table from the FIFA API.
	TopCardClient interface {
		GetTopCards(ctx context.Context, seasonID uint) ([]football.TopCard, error)
	}

	// TopCardRepository saves a season's disciplinary cards table.
	TopCardRepository interface {
		SaveTopCards(ctx context.Context, cards []football.TopCard) error
	}

	// TopCardReader reads a season's stored disciplinary cards table.
	TopCardReader interface {
		ListTopCards(ctx context.Context, seasonID uint) ([]football.TopCardEntry, error)
	}

	// FetchTopCards saves the disciplinary cards table of a season.
	FetchTopCards struct {
		c       TopCardClient
		r       TopCardRepository
		players PlayerEnsurer
	}

	// ListTopCards reads a season's stored disciplinary cards table.
	ListTopCards struct {
		r TopCardReader
	}
)

// NewFetchTopCards wires a FetchTopCards from its client and repository.
func NewFetchTopCards(c TopCardClient, r TopCardRepository) *FetchTopCards {
	return &FetchTopCards{
		c: c,
		r: r,
	}
}

// NewListTopCards wires a ListTopCards from its repository.
func NewListTopCards(r TopCardReader) *ListTopCards {
	return &ListTopCards{
		r: r,
	}
}

// WithPlayerFallback returns a FetchTopCards that first saves, through ensure, the
// players its payload references that the squads left out.
func (uc FetchTopCards) WithPlayerFallback(ensure PlayerEnsurer) *FetchTopCards {
	uc.players = ensure

	return &uc
}

// Execute fetches and saves the disciplinary cards table of the season, keeping
// only players who received at least one card.
func (uc FetchTopCards) Execute(ctx context.Context, season football.Season) error {
	players, err := uc.c.GetTopCards(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	cards := make([]football.TopCard, 0, len(players))

	for _, player := range players {
		if player.YellowCards+player.DoubleYellowCards+player.RedCards > 0 {
			cards = append(cards, player)
		}
	}

	ids := make([]uint, len(cards))
	for i, card := range cards {
		ids[i] = card.PlayerID
	}

	if uc.players != nil {
		if err := uc.players.Ensure(ctx, ids); err != nil {
			return err
		}
	}

	return uc.r.SaveTopCards(ctx, cards)
}

// Execute returns the stored disciplinary cards table of a season by FIFA's rank.
func (uc ListTopCards) Execute(ctx context.Context, seasonID uint) ([]football.TopCardEntry, error) {
	return uc.r.ListTopCards(ctx, seasonID)
}
