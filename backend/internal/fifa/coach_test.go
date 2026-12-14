package fifa

import (
	"testing"
	"time"

	"almanaque/pkg/football"
)

func TestClient_GetCoaches(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/coaches/season/255711?count=500", "coaches_255711.json")

	got, err := c.GetCoaches(t.Context(), 255711)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}

	assertEqual(t, got[0], football.Coach{
		CoachID:     357966,
		SeasonID:    255711,
		TeamID:      43879,
		Name:        "Regis BOGAERT",
		BirthDate:   time.Date(1961, time.March, 3, 0, 0, 0, 0, time.UTC),
		CountryCode: "FRA",
		Role:        football.AssistantManager,
	})
	assertEqual(t, got[1].CoachID, uint(177583))
	assertEqual(t, got[1].Role, football.Manager)
}

func TestClient_GetCoaches_Empty(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/coaches/season/1?count=500", "empty_results.json")

	got, err := c.GetCoaches(t.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 0 {
		t.Fatalf("len = %d, want 0", len(got))
	}
}

func TestCoachRole_String(t *testing.T) {
	t.Parallel()

	assertEqual(t, football.Manager.String(), "Manager")
	assertEqual(t, football.AssistantManager.String(), "AssistantManager")
	// FIFA's own "unknown".
	assertEqual(t, football.CoachRole(9999).String(), "Unknown")
}
