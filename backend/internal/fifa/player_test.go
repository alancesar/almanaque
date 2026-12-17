package fifa

import (
	"errors"
	"testing"
	"time"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

func TestClient_GetPlayer(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/players/58666", "player_58666.json")

	got, err := c.GetPlayer(t.Context(), 58666)
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, got.PlayerID, uint(58666))
	assertEqual(t, got.Name, "Fryedryk SZERFKE")
	assertEqual(t, got.ShortName, "Fryedryk SZERFKE")
	assertEqual(t, got.BirthDate, time.Date(1909, time.September, 7, 0, 0, 0, 0, time.UTC))
	// FIFA has no figures for him: zero, not an error.
	assertEqual(t, got.Weight, float32(0))
	assertEqual(t, got.Height, float32(0))
}

func TestClient_GetPlayer_Unknown(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/players/999999999", "player_null.json")

	_, err := c.GetPlayer(t.Context(), 999999999)
	if !errors.Is(err, apperr.ErrRecordNotFound) {
		t.Fatalf("err = %v, want ErrRecordNotFound", err)
	}
}

func TestClient_GetPlayerPhotos(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/players/seasons/255711?count=1000", "season_players_255711.json")

	got, err := c.GetPlayerPhotos(t.Context(), 255711)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}

	assertEqual(t, got[0], football.PlayerPhoto{
		PlayerID:    370456,
		PictureGUID: "ED0D521C-8D83-45C7-ABFCAE45BF479906",
		PictureURL:  "https://digitalhub.fifa.com/transform/ed0d521c-8d83-45c7-abfc-ae45bf479906/1443091713",
	})
}

// An edition without pictures (2018) sends a PlayerPicture of nulls for each
// player: nothing to store, not an error.
func TestClient_GetPlayerPhotos_NoPictures(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/players/seasons/254645?count=1000", "season_players_254645.json")

	got, err := c.GetPlayerPhotos(t.Context(), 254645)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 0 {
		t.Fatalf("len = %d, want 0", len(got))
	}
}
