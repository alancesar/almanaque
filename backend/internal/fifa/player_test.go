package fifa

import (
	"errors"
	"testing"
	"time"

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
	if !errors.Is(err, football.ErrRecordNotFound) {
		t.Fatalf("err = %v, want ErrRecordNotFound", err)
	}
}
