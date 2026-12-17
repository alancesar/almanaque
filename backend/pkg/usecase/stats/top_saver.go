package stats

import (
	"context"

	"almanaque/pkg/football"
)

type (
	// TopSaverClient fetches a season's goalkeeper saves table from the FIFA API.
	TopSaverClient interface {
		GetTopSavers(ctx context.Context, seasonID uint) ([]football.TopSaver, error)
	}

	// TopSaverRepository saves a season's goalkeeper saves table.
	TopSaverRepository interface {
		SaveTopSavers(ctx context.Context, savers []football.TopSaver) error
	}

	// TopSaverReader reads a season's stored goalkeeper saves table.
	TopSaverReader interface {
		ListTopSavers(ctx context.Context, seasonID uint) ([]football.TopSaverEntry, error)
	}

	// FetchTopSavers saves the goalkeeper saves table of a season.
	FetchTopSavers struct {
		c       TopSaverClient
		r       TopSaverRepository
		players PlayerEnsurer
	}

	// ListTopSavers reads a season's stored goalkeeper saves table.
	ListTopSavers struct {
		r TopSaverReader
	}
)

// NewFetchTopSavers wires a FetchTopSavers from its client and repository.
func NewFetchTopSavers(c TopSaverClient, r TopSaverRepository) *FetchTopSavers {
	return &FetchTopSavers{
		c: c,
		r: r,
	}
}

// NewListTopSavers wires a ListTopSavers from its repository.
func NewListTopSavers(r TopSaverReader) *ListTopSavers {
	return &ListTopSavers{
		r: r,
	}
}

// WithPlayerFallback returns a FetchTopSavers that first saves, through ensure, the
// players its payload references that the squads left out.
func (uc FetchTopSavers) WithPlayerFallback(ensure PlayerEnsurer) *FetchTopSavers {
	uc.players = ensure

	return &uc
}

// Execute fetches and saves the goalkeeper saves table of the season, keeping
// only goalkeepers who recorded at least one save.
func (uc FetchTopSavers) Execute(ctx context.Context, season football.Season) error {
	players, err := uc.c.GetTopSavers(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	savers := make([]football.TopSaver, 0, len(players))

	for _, player := range players {
		if player.Saves > 0 {
			savers = append(savers, player)
		}
	}

	ids := make([]uint, len(savers))
	for i, saver := range savers {
		ids[i] = saver.PlayerID
	}

	if uc.players != nil {
		if err := uc.players.Ensure(ctx, ids); err != nil {
			return err
		}
	}

	return uc.r.SaveTopSavers(ctx, savers)
}

// Execute returns the stored goalkeeper saves table of a season by FIFA's rank.
func (uc ListTopSavers) Execute(ctx context.Context, seasonID uint) ([]football.TopSaverEntry, error) {
	return uc.r.ListTopSavers(ctx, seasonID)
}
