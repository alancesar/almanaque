package usecase

import (
	"slices"
	"testing"

	"almanaque/internal/database"
	"almanaque/pkg/football"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSavePlayerPhotos_ReturnsOnlyNewOrChangedGUIDs(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := newBackfillDB(t)
	repository := database.NewPostgres(db)

	mustExec(t, db, `INSERT INTO player (player_id, name) VALUES (1, 'One'), (2, 'Two')`)

	photos := []football.PlayerPhoto{
		{PlayerID: 1, PictureGUID: "AAA", PictureURL: "https://cdn/1"},
		{PlayerID: 2, PictureGUID: "BBB", PictureURL: "https://cdn/2"},
		// not a stored player: nothing to update, no event to publish
		{PlayerID: 3, PictureGUID: "CCC", PictureURL: "https://cdn/3"},
	}

	changed, err := repository.SavePlayerPhotos(t.Context(), photos)
	if err != nil {
		t.Fatal(err)
	}

	slices.Sort(changed)

	if !slices.Equal(changed, []uint{1, 2}) {
		t.Fatalf("first save changed %v, want [1 2]", changed)
	}

	// the same pictures again change nothing
	changed, err = repository.SavePlayerPhotos(t.Context(), photos)
	if err != nil {
		t.Fatal(err)
	}

	if len(changed) != 0 {
		t.Fatalf("second save changed %v, want none", changed)
	}

	// FIFA replaces player 2's picture
	photos[1] = football.PlayerPhoto{PlayerID: 2, PictureGUID: "DDD", PictureURL: "https://cdn/2b"}

	changed, err = repository.SavePlayerPhotos(t.Context(), photos)
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(changed, []uint{2}) {
		t.Fatalf("replacement changed %v, want [2]", changed)
	}

	var url, guid string
	if err := db.QueryRowContext(t.Context(), `SELECT photo_url, photo_guid FROM player WHERE player_id = 2`).Scan(&url, &guid); err != nil {
		t.Fatal(err)
	}

	if url != "https://cdn/2b" || guid != "DDD" {
		t.Fatalf("player 2 = %q %q, want the replacement", url, guid)
	}

	// the stored player still reads back (SELECT * maps the new columns)
	if _, err := repository.GetPlayerByID(t.Context(), 2); err != nil {
		t.Fatal(err)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSavePlayerPhotos_Empty(t *testing.T) {
	changed, err := database.NewPostgres(nil).SavePlayerPhotos(t.Context(), nil)
	if err != nil || changed != nil {
		t.Fatalf("got %v, %v, want nil, nil", changed, err)
	}
}
