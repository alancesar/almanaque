package player

import (
	"testing"

	"almanaque/internal/testdb"

	"almanaque/internal/database"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSavePlayerPhotos_StoresAndReplacesThePicture(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := testdb.Open(t)
	repository := database.NewPostgres(db)

	testdb.Exec(t, db, `INSERT INTO player (player_id, name) VALUES (1, 'One'), (2, 'Two')`)

	photos := []football.PlayerPhoto{
		{PlayerID: 1, PictureGUID: "AAA", PictureURL: "https://cdn/1"},
		{PlayerID: 2, PictureGUID: "BBB", PictureURL: "https://cdn/2"},
		// not a stored player: skipped, not an error
		{PlayerID: 3, PictureGUID: "CCC", PictureURL: "https://cdn/3"},
	}

	if err := repository.SavePlayerPhotos(t.Context(), photos); err != nil {
		t.Fatal(err)
	}

	assertPlayerPhoto(t, db, 1, "https://cdn/1", "AAA")
	assertPlayerPhoto(t, db, 2, "https://cdn/2", "BBB")

	var stored int
	if err := db.GetContext(t.Context(), &stored, `SELECT count(*) FROM player`); err != nil || stored != 2 {
		t.Fatalf("players = %d, %v, want the 2 seeded and no row for player 3", stored, err)
	}

	// the same pictures again leave the rows as they are
	var before string
	if err := db.GetContext(t.Context(), &before, `SELECT updated_at::text FROM player WHERE player_id = 1`); err != nil {
		t.Fatal(err)
	}

	if err := repository.SavePlayerPhotos(t.Context(), photos); err != nil {
		t.Fatal(err)
	}

	var after string
	if err := db.GetContext(t.Context(), &after, `SELECT updated_at::text FROM player WHERE player_id = 1`); err != nil {
		t.Fatal(err)
	}

	if before != after {
		t.Fatalf("updated_at changed from %s to %s on an unchanged picture", before, after)
	}

	// FIFA replaces player 2's picture
	photos[1] = football.PlayerPhoto{PlayerID: 2, PictureGUID: "DDD", PictureURL: "https://cdn/2b"}

	if err := repository.SavePlayerPhotos(t.Context(), photos); err != nil {
		t.Fatal(err)
	}

	assertPlayerPhoto(t, db, 2, "https://cdn/2b", "DDD")

	// the stored player still reads back (SELECT * maps the new columns)
	if _, err := repository.GetPlayerByID(t.Context(), 2); err != nil {
		t.Fatal(err)
	}
}

func assertPlayerPhoto(t *testing.T, db *sqlx.DB, playerID uint, wantURL, wantGUID string) {
	t.Helper()

	var url, guid string
	if err := db.QueryRowContext(t.Context(), `SELECT photo_url, photo_guid FROM player WHERE player_id = $1`, playerID).Scan(&url, &guid); err != nil {
		t.Fatal(err)
	}

	if url != wantURL || guid != wantGUID {
		t.Fatalf("player %d = %q %q, want %q %q", playerID, url, guid, wantURL, wantGUID)
	}
}
