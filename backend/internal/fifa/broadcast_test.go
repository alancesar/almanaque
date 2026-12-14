package fifa

import "testing"

func TestClient_GetBroadcasts(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/watch/season/285023/BRA", "broadcasts_285023_BRA.json")

	got, err := c.GetBroadcasts(t.Context(), 285023, "BRA")
	if err != nil {
		t.Fatal(err)
	}

	// Two matches kept from the 104 of the 2026 World Cup: the opener with its
	// first three channels, and the final with six.
	if len(got) != 9 {
		t.Fatalf("len(broadcasts) = %d, want 9", len(got))
	}

	first := got[0]
	assertEqual(t, first.MatchID, uint(400021443))
	assertEqual(t, first.CountryCode, "BRA")
	assertEqual(t, first.ChannelID, uint(914))
	assertEqual(t, first.Name, "GETV")
	assertEqual(t, first.LogoURL, "https://extranets.fifa.com/TvStationPhotos/914.png")
	// FIFA sends this one with a leading space.
	assertEqual(t, first.URL, "https://globoplay.globo.com/categorias/ge-tv/")

	// The final starts after the opener's three channels; the GETV line of the
	// final comes with a trailing tab.
	assertEqual(t, got[3].MatchID, uint(400021543))
	assertEqual(t, got[5].ChannelID, uint(914))
	assertEqual(t, got[5].URL, "https://globoplay.globo.com/categorias/ge-tv/")

	for _, b := range got {
		if b.URL != "" && b.URL[len(b.URL)-1] <= ' ' {
			t.Errorf("URL %q keeps trailing whitespace", b.URL)
		}
	}
}

func TestClient_GetBroadcasts_Null(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/watch/season/289120/BRA", "broadcasts_null.json")

	got, err := c.GetBroadcasts(t.Context(), 289120, "BRA")
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 0 {
		t.Errorf("len(broadcasts) = %d, want 0", len(got))
	}
}

func TestBroadcastsResponse_ToDomain_RepeatedChannel(t *testing.T) {
	t.Parallel()

	response := BroadcastsResponse{
		IDCountry: "BRA",
		Matches: []BroadcastMatchResponse{{
			IDMatch: "1",
			Sources: []BroadcastSourceResponse{
				{IDChannel: "30", Name: "Globoplay", URL: ""},
				{IDChannel: "30", Name: "Globoplay (dub)", URL: "https://x"},
				{IDChannel: "x", Name: "no id"},
			},
		}},
	}

	got := response.ToDomain()
	if len(got) != 1 || got[0].Name != "Globoplay" {
		t.Errorf("ToDomain() = %+v, want only the first Globoplay line", got)
	}
}
