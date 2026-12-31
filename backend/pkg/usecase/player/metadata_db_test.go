package player

import (
	"testing"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/football"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestPlayerMetadata_NamesThePlayerOnReads(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	ctx := t.Context()

	if err := repository.SavePlayers(ctx, []football.Player{
		{PlayerID: 1, Name: "Ivan PERISIC", ShortName: "PERISIC"},
		{PlayerID: 2, Name: "Ally McCOIST", ShortName: "McCOIST"},
		{PlayerID: 3, Name: "Lamine YAMAL", ShortName: "LAMINE YAMAL"},
		{PlayerID: 4, Name: "Matej KOVAR", ShortName: "KOVAR"},
	}); err != nil {
		t.Fatal(err)
	}

	testdb.Exec(t, db, `INSERT INTO player_metadata (player_id, fjelstul_id, name, short_name, full_name) VALUES
		(1, 'P-00001', 'Ivan Perišić', 'Perišić', NULL), (2, 'P-00002', 'Ally McCoist', 'McCoist', 'Alistair Murdoch McCoist'),
		(4, NULL, 'Matěj Kovář', NULL, NULL)`)

	for _, tt := range []struct {
		id                        uint
		name, shortName, fullName string
	}{
		{1, "Ivan Perišić", "Perišić", ""},
		{2, "Ally McCoist", "McCoist", "Alistair Murdoch McCoist"},
		{3, "Lamine YAMAL", "LAMINE YAMAL", ""},
		{4, "Matěj Kovář", "KOVAR", ""},
	} {
		got, err := repository.GetPlayerByID(ctx, tt.id)
		if err != nil {
			t.Fatal(err)
		}

		if got.Name != tt.name || got.ShortName != tt.shortName || got.FullName != tt.fullName {
			t.Errorf("player %d = %q / %q / %q, want %q / %q / %q", tt.id, got.Name, got.ShortName, got.FullName, tt.name, tt.shortName, tt.fullName)
		}
	}

	// FIFA's spelling and the curated one both find him.
	for _, query := range []string{"perisic", "Perišić"} {
		found, err := NewSearchPlayers(repository).Execute(ctx, query)
		if err != nil || len(found) != 1 || found[0].Name != "Ivan Perišić" {
			t.Errorf("search %q = %+v, err = %v, want Ivan Perišić", query, found, err)
		}
	}

	// The player table keeps what FIFA sent.
	var stored string
	if err := db.GetContext(ctx, &stored, `SELECT name FROM player WHERE player_id = 1`); err != nil || stored != "Ivan PERISIC" {
		t.Errorf("stored name = %q, %v, want FIFA's", stored, err)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestPlayerPhoto_CreditsTheProfile(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := testdb.Open(t)
	repository := database.NewPostgres(db)
	ctx := t.Context()

	if err := repository.SavePlayers(ctx, []football.Player{{PlayerID: 1, Name: "Lothar MATTHAEUS"}, {PlayerID: 2, Name: "Guillermo STABILE"}, {PlayerID: 3, Name: "PELE"}}); err != nil {
		t.Fatal(err)
	}

	testdb.Exec(t, db, `INSERT INTO player_metadata (player_id, name, photo_url, photo_downloaded_at, photo_source_url, photo_author, photo_license, photo_license_url) VALUES
		(1, 'A', 'a', now(), 'https://commons.wikimedia.org/wiki/File:A.jpg', 'Steffen Prößdorf', 'CC BY-SA 4.0', 'https://creativecommons.org/licenses/by-sa/4.0'),
		(2, 'B', 'b', now(), 'https://commons.wikimedia.org/wiki/File:B.jpg', NULL, 'Public domain', NULL)`)
	testdb.Exec(t, db, `INSERT INTO player_metadata (player_id, name) VALUES (3, 'C')`)

	for id, want := range map[uint]*football.PhotoCredit{
		1: {
			SourceURL: "https://commons.wikimedia.org/wiki/File:A.jpg", Author: "Steffen Prößdorf",
			License: "CC BY-SA 4.0", LicenseURL: "https://creativecommons.org/licenses/by-sa/4.0",
		},
		2: {SourceURL: "https://commons.wikimedia.org/wiki/File:B.jpg", License: "Public domain"},
		3: nil,
	} {
		profile, err := NewGetPlayerProfile(repository).Execute(ctx, id)
		if err != nil {
			t.Fatal(err)
		}

		if got := profile.PhotoCredit; (got == nil) != (want == nil) || got != nil && *got != *want {
			t.Errorf("player %d credit = %+v, want %+v", id, got, want)
		}
	}
}
