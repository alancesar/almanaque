package database

import (
	"context"
	"database/sql"
	"errors"

	"almanaque/internal/database/entity"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

const (
	searchPlayersLimit = 20
)

type (
	seasonAwardKey struct {
		seasonID uint
		kind     football.AwardKind
		playerID uint
	}
)

// SaveSeasonAwards stores the awards of a season in a single transaction;
// winners missing from player are skipped and existing rows are updated.
func (p Postgres) SaveSeasonAwards(ctx context.Context, awards []football.SeasonAward) error {
	awards, err := filterKnownPlayers(ctx, p, awards, func(a football.SeasonAward) uint { return a.PlayerID })
	if err != nil || len(awards) == 0 {
		return err
	}

	rows := dedupeByKey(awards,
		func(a football.SeasonAward) seasonAwardKey {
			return seasonAwardKey{seasonID: a.SeasonID, kind: a.Kind, playerID: a.PlayerID}
		},
		entity.NewSeasonAward)

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO season_award (season_id, kind, player_id, team_id, position)
			VALUES (:season_id, :kind, :player_id, :team_id, :position)
			ON CONFLICT (season_id, kind, player_id) DO UPDATE SET
				team_id = EXCLUDED.team_id, position = EXCLUDED.position`, rows)
	})
}

// ListAwards returns every stored award, newest edition first, each with its
// player and team. A season's awards come in the order of the award kinds.
func (p Postgres) ListAwards(ctx context.Context) ([]football.AwardEntry, error) {
	return p.listAwards(ctx, "", nil)
}

// ListSeasonAwards returns the awards of one season with their player and team.
func (p Postgres) ListSeasonAwards(ctx context.Context, seasonID uint) ([]football.AwardEntry, error) {
	return p.listAwards(ctx, "WHERE a.season_id = $1", []any{seasonID})
}

// GetPlayerProfile returns a player with every award won and the credit of the
// photo Wikimedia Commons has, if any, or an error wrapping
// apperr.ErrRecordNotFound when the player is unknown.
func (p Postgres) GetPlayerProfile(ctx context.Context, playerID uint) (football.PlayerProfile, error) {
	player, err := p.GetPlayerByID(ctx, playerID)
	if err != nil {
		return football.PlayerProfile{}, err
	}

	awards, err := p.listAwards(ctx, "WHERE a.player_id = $1", []any{playerID})
	if err != nil {
		return football.PlayerProfile{}, err
	}

	credit, err := p.getPhotoCredit(ctx, playerID)
	if err != nil {
		return football.PlayerProfile{}, err
	}

	return football.PlayerProfile{Player: player, Awards: awards, PhotoCredit: credit}, nil
}

// SearchPlayers returns up to 20 players whose name contains query, ignoring
// case, ordered by name. FIFA's spelling and the curated one both match, so
// "Perisic" and "Perišić" find the same player.
func (p Postgres) SearchPlayers(ctx context.Context, query string) ([]football.Player, error) {
	var rows []entity.PlayerListing

	pattern := "%" + escapeLike(query) + "%"
	if err := p.db.SelectContext(ctx, &rows, selectPlayers+`
		WHERE p.name ILIKE $1 OR p.short_name ILIKE $1
		   OR pm.name ILIKE $1 OR pm.short_name ILIKE $1
		ORDER BY COALESCE(pm.name, p.name), p.player_id
		LIMIT $2`, pattern, searchPlayersLimit); err != nil {
		return nil, err
	}

	players := make([]football.Player, len(rows))
	for i, row := range rows {
		players[i] = row.ToDomain()
	}

	return players, nil
}

func (p Postgres) listAwards(ctx context.Context, where string, args []any) ([]football.AwardEntry, error) {
	var rows []entity.SeasonAwardYear
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT a.*, s.competition_id, COALESCE(EXTRACT(YEAR FROM s.start_date), 0)::bigint AS year
		FROM season_award a
		JOIN season s ON s.season_id = a.season_id
		`+where+`
		ORDER BY year DESC, a.season_id, a.position, a.kind, a.player_id`, args...); err != nil {
		return nil, err
	}

	return hydratePlayerRankings(ctx, p, rows,
		func(r entity.SeasonAwardYear) (uint, uint) { return r.PlayerID, r.TeamID },
		func(r entity.SeasonAwardYear, pl football.Player, t football.Team) football.AwardEntry {
			return football.AwardEntry{SeasonAward: r.ToDomain(), CompetitionID: r.CompetitionID, Year: r.Year, Player: pl, Team: t}
		})
}

// getPhotoCredit returns the credit of the player's Wikimedia Commons photo, or
// nil when there is none or it was not downloaded yet: a credit is of the file that
// is stored.
func (p Postgres) getPhotoCredit(ctx context.Context, playerID uint) (*football.PhotoCredit, error) {
	var row entity.PlayerPhotoCredit
	if err := p.db.GetContext(ctx, &row, `
		SELECT photo_source_url, photo_author, photo_license, photo_license_url
		FROM player_metadata
		WHERE player_id = $1 AND photo_url IS NOT NULL AND photo_downloaded_at IS NOT NULL`, playerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil //nolint:nilnil // a player without a credit is the normal case, not an error
		}

		return nil, err
	}

	credit := row.ToDomain()

	return &credit, nil
}

// escapeLike escapes the wildcards of a LIKE pattern so a search for "100%"
// does not match everything.
func escapeLike(s string) string {
	out := make([]byte, 0, len(s))

	for i := range len(s) {
		if c := s[i]; c == '\\' || c == '%' || c == '_' {
			out = append(out, '\\')
		}

		out = append(out, s[i])
	}

	return string(out)
}
