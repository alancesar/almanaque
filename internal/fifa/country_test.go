package fifa

import (
	"fifa-dataset/pkg/football"
	"testing"
)

func TestClient_GetCountry(t *testing.T) {
	c := newTestClient(t, "/countries/BRA", "country.json")

	got, err := c.GetCountry("BRA")
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, got, football.Country{
		CountryCode: "BRA",
		Name:        "Brazil",
		Alias:       "Brazil",
		ISO2Code:    "BR",
		ISO3Code:    "BRA",
	})
}

func TestClient_GetCountries(t *testing.T) {
	c := newTestClient(t, "/countries?count=200", "countries.json")

	got, err := c.GetCountries()
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, got, []football.Country{
		{
			CountryCode: "BRA",
			Name:        "Brazil",
			Alias:       "Brazil",
			ISO2Code:    "BR",
			ISO3Code:    "BRA",
		},
	})
}
