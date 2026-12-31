package database

import (
	"context"

	"almanaque/pkg/job"
)

// SavePlayerNames stores the names in player_metadata, all or none, replacing the
// ones each player had. The photos, and the players that are not among them, are left
// untouched.
func (p Postgres) SavePlayerNames(ctx context.Context, names []job.PlayerNames) error {
	ids := make([]int64, len(names))
	fjelstulIDs := make([]string, len(names))
	wikidataIDs := make([]string, len(names))
	fullNames := make([]string, len(names))
	displayNames := make([]string, len(names))
	shortNames := make([]string, len(names))

	for i, player := range names {
		ids[i] = int64(player.PlayerID) //nolint:gosec // the usecase takes no ID over the int64 limit
		fjelstulIDs[i] = player.FjelstulID
		wikidataIDs[i] = player.WikidataID
		displayNames[i] = player.Name
		shortNames[i] = player.ShortName
		fullNames[i] = player.FullName
	}

	_, err := p.db.ExecContext(ctx, `
		INSERT INTO player_metadata (player_id, fjelstul_id, wikidata_id, name, short_name, full_name)
		SELECT v.player_id, NULLIF(v.fjelstul_id, ''), NULLIF(v.wikidata_id, ''), v.name, NULLIF(v.short_name, ''), NULLIF(v.full_name, '')
		FROM unnest($1::bigint[], $2::text[], $3::text[], $4::text[], $5::text[], $6::text[])
			AS v(player_id, fjelstul_id, wikidata_id, name, short_name, full_name)
		ON CONFLICT (player_id) DO UPDATE SET
			fjelstul_id = EXCLUDED.fjelstul_id,
			wikidata_id = EXCLUDED.wikidata_id,
			name = EXCLUDED.name,
			short_name = EXCLUDED.short_name,
			full_name = EXCLUDED.full_name`, ids, fjelstulIDs, wikidataIDs, displayNames, shortNames, fullNames)

	return err
}
