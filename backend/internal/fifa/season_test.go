package fifa

import (
	"errors"
	"testing"

	"fifa-dataset/pkg/football"
)

func TestClient_GetSeason(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/seasons/285023", "season.json")

	got, err := c.GetSeason(t.Context(), 285023)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.Members) != 48 {
		t.Errorf("Members length = %d, want 48", len(got.Members))
	}

	assertEqual(t, got.SeasonID, uint(285023))
	assertEqual(t, got.CompetitionID, uint(17))
	assertEqual(t, got.Name, "FIFA World Cup 2026™")
	assertEqual(t, got.Abbreviation, "FWC 2026")
	assertEqual(t, got.StartDate.Year(), 2026)
	assertEqual(t, got.EndDate.Year(), 2026)
	assertEqual(t, got.HostTeams, []uint{43921, 43899, 43911})
}

func TestClient_GetSeason_NullBody(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/seasons/289085", "season_null.json")

	if _, err := c.GetSeason(t.Context(), 289085); !errors.Is(err, football.ErrRecordNotFound) {
		t.Errorf("err = %v, want football.ErrRecordNotFound", err)
	}
}
