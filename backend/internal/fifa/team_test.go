package fifa

import (
	"testing"

	"fifa-dataset/pkg/football"
)

func TestClient_GetTeam(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/teams/1884426", "team.json")

	got, err := c.GetTeam(t.Context(), 1884426)
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, got, football.Team{
		TeamID:            1884426,
		CountryCode:       "BRA",
		AssociationCode:   "BRA",
		ConfederationCode: "CONMEBOL",
		Name:              "Palmeiras",
		DisplayName:       "PAL",
		ShortName:         "Palmeiras",
		Gender:            football.Male,
		Type:              football.Club,
		AgeType:           football.Main,
	})
}
