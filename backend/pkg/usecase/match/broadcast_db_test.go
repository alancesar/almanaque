package match

import (
	"context"
	"errors"
	"testing"

	"almanaque/internal/database"
	"almanaque/internal/testdb"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestBroadcasts_ReplacedPerSeasonAndCountry(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := testdb.Open(t)
	testdb.SeedRecomputeSeason(t, db)

	repository := database.NewPostgres(db)

	testdb.Exec(t, db, `DELETE FROM broadcast_country`)

	for _, code := range []string{"BRA", "POR"} {
		if err := repository.AddBroadcastCountry(ctx, code); err != nil {
			t.Fatal(err)
		}
	}

	// Adding a country twice changes nothing.
	if err := repository.AddBroadcastCountry(ctx, "BRA"); err != nil {
		t.Fatal(err)
	}

	save := func(country string, broadcasts ...football.Broadcast) {
		t.Helper()

		if err := repository.SaveSeasonBroadcasts(ctx, testdb.RecomputeSeasonID, country, broadcasts); err != nil {
			t.Fatal(err)
		}
	}

	save("BRA",
		football.Broadcast{MatchID: 1, ChannelID: 30, Name: "Globoplay", URL: "https://g"},
		football.Broadcast{MatchID: 1, ChannelID: 25, Name: "TV Globo"},
		football.Broadcast{MatchID: 1, ChannelID: 25, Name: "TV Globo (again)"},
		football.Broadcast{MatchID: 999, ChannelID: 1, Name: "match FIFA lists but we have not stored"},
	)
	save("POR", football.Broadcast{MatchID: 1, ChannelID: 7, Name: "RTP"})

	testdb.AssertCount(t, db, "match_broadcast", 3)

	got, err := NewGetMatchBroadcasts(repository).Execute(ctx, 1, "")
	if err != nil {
		t.Fatal(err)
	}

	// The default country is Brazil; a repeated channel keeps its last line.
	if len(got) != 2 || got[0].Name != "Globoplay" || got[1].Name != "TV Globo (again)" || got[0].CountryCode != "BRA" || got[0].URL != "https://g" {
		t.Fatalf("broadcasts of match 1 in BRA = %+v", got)
	}

	// A new fetch of BRA replaces its rows and leaves POR's alone.
	save("BRA", football.Broadcast{MatchID: 2, ChannelID: 30, Name: "Globoplay"})

	if got, _ = NewGetMatchBroadcasts(repository).Execute(ctx, 1, "bra"); len(got) != 0 {
		t.Errorf("match 1 in BRA after the second fetch = %+v, want none", got)
	}

	if got, _ = NewGetMatchBroadcasts(repository).Execute(ctx, 1, "POR"); len(got) != 1 {
		t.Errorf("match 1 in POR = %+v, want RTP kept", got)
	}

	// An empty listing clears the country, only for this season's matches.
	save("BRA")
	testdb.AssertCount(t, db, "match_broadcast", 1)
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestBroadcasts_CountryList(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	ctx := context.Background()
	db := testdb.Open(t)
	testdb.SeedRecomputeSeason(t, db)

	repository := database.NewPostgres(db)

	testdb.Exec(t, db, `DELETE FROM broadcast_country`)

	for _, code := range []string{"BRA", "POR"} {
		if err := repository.AddBroadcastCountry(ctx, code); err != nil {
			t.Fatal(err)
		}
	}

	if err := repository.SaveSeasonBroadcasts(ctx, testdb.RecomputeSeasonID, "POR", []football.Broadcast{{MatchID: 1, ChannelID: 7, Name: "RTP"}}); err != nil {
		t.Fatal(err)
	}

	// Only configured countries are served.
	if _, err := NewGetMatchBroadcasts(repository).Execute(ctx, 1, "ARG"); !errors.Is(err, apperr.ErrInvalidInput) {
		t.Errorf("err = %v, want ErrInvalidInput for a country that is not configured", err)
	}

	// Per-season counts for the admin.
	countries, err := repository.ListBroadcastCountries(ctx, testdb.RecomputeSeasonID)
	if err != nil {
		t.Fatal(err)
	}

	if len(countries) != 2 || countries[0].CountryCode != "BRA" || countries[0].Channels != 0 || countries[1].CountryCode != "POR" || countries[1].Matches != 1 || countries[1].Channels != 1 {
		t.Errorf("countries = %+v, want BRA empty and POR with 1 match and 1 channel", countries)
	}

	// Removing a country keeps what it has stored.
	if err := repository.RemoveBroadcastCountry(ctx, "POR"); err != nil {
		t.Fatal(err)
	}

	testdb.AssertCount(t, db, "match_broadcast", 1)

	if err := repository.RemoveBroadcastCountry(ctx, "POR"); !errors.Is(err, apperr.ErrRecordNotFound) {
		t.Errorf("removing a country that is not on the list: err = %v, want ErrRecordNotFound", err)
	}
}
