package fifa

import (
	"testing"

	"fifa-dataset/pkg/football"
)

func TestClient_GetCountry(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/countries/BRA", "country.json")

	got, err := c.GetCountry(t.Context(), "BRA")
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
	t.Parallel()

	c := newClientTestClient(t, "/countries?count=300", "countries.json")

	got, err := c.GetCountries(t.Context())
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
