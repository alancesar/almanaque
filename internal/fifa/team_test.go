package fifa

import (
	"fifa-dataset/pkg/football"
	"testing"
)

func TestClient_GetTeam(t *testing.T) {
	c := newTestClient(t, "/teams/1903518", "team.json")

	got, err := c.GetTeam(1903518)
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, got, football.Team{
		TeamID:            1903518,
		CountryCode:       "MEX",
		AssociationCode:   "MEX",
		ConfederationCode: "CONCACAF",
		Name:              "América",
		DisplayName:       "CFA",
		ShortName:         "Club América",
		Gender:            football.Male,
		Type:              football.Club,
	})
}
