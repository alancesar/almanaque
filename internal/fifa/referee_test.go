package fifa

import (
	"fifa-dataset/pkg/football"
	"testing"
	"time"
)

func TestClient_GetReferees(t *testing.T) {
	c := newTestClient(t, "/seasonreferees/season/255711", "referees.json")

	got, err := c.GetReferees(255711)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 10 {
		t.Fatalf("len = %d, want 10", len(got))
	}

	birthDate, _ := time.Parse(time.RFC3339, "1977-10-14T00:00:00Z")
	assertEqual(t, got[0], football.Referee{
		RefereeID:       221377,
		AssociationCode: "VEN",
		Name:            "Juan SOTO",
		Alias:           "Juan SOTO",
		CountryCode:     "VEN",
		BirthDate:       birthDate,
		Role:            football.MainReferee,
		Height:          183,
		Weight:          79,
	})
}
