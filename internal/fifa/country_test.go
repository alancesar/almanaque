package fifa

import (
	"fifa-dataset/pkg/football"
	"testing"
)

func TestClient_GetCountry(t *testing.T) {
	c := newTestClient(t, "/countries/MEX", "country.json")

	got, err := c.GetCountry("MEX")
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, got, football.Country{
		CountryCode: "MEX",
		Name:        "Mexico",
		Alias:       "Mexico",
		ISO2Code:    "MX",
		ISO3Code:    "MEX",
	})
}
