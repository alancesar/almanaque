package usecase

import (
	"context"
	"testing"
	"time"

	"fifa-dataset/internal/database"
	"fifa-dataset/pkg/football"
)

// seedWorldCup stores the rows the season read-model tests hang off: Argentina
// (team 1), France (team 2) and Qatar (team 4) under the FIFA confederation,
// the World Cup, and its Qatar 2022 season (255711). It goes through the
// repository so that every column the entities scan is filled.
func seedWorldCup(t *testing.T, repository *database.Postgres) {
	t.Helper()

	ctx := context.Background()

	for _, country := range []football.Country{
		{CountryCode: "ARG", Name: "Argentina", Alias: "Argentina", ISO2Code: "AR", ISO3Code: "ARG"},
		{CountryCode: "FRA", Name: "France", Alias: "France", ISO2Code: "FR", ISO3Code: "FRA"},
		{CountryCode: "QAT", Name: "Qatar", Alias: "Qatar", ISO2Code: "QA", ISO3Code: "QAT"},
	} {
		if err := repository.SaveCountry(ctx, country); err != nil {
			t.Fatal(err)
		}
	}

	if err := repository.SaveConfederation(ctx, football.Confederation{ConfederationCode: "FIFA", Name: "FIFA", Acronym: "FIFA", CountryCode: "ARG"}); err != nil {
		t.Fatal(err)
	}

	for _, team := range []football.Team{
		{TeamID: 1, CountryCode: "ARG", AssociationCode: "ARG", ConfederationCode: "FIFA", Name: "Argentina"},
		{TeamID: 2, CountryCode: "FRA", AssociationCode: "FRA", ConfederationCode: "FIFA", Name: "France"},
		{TeamID: 4, CountryCode: "QAT", AssociationCode: "QAT", ConfederationCode: "FIFA", Name: "Qatar"},
	} {
		if err := repository.SaveTeam(ctx, team); err != nil {
			t.Fatal(err)
		}
	}

	if err := repository.SaveCompetition(ctx, football.Competition{CompetitionID: 17, Name: "FIFA World Cup", Gender: football.Male}); err != nil {
		t.Fatal(err)
	}

	if err := repository.SaveSeason(ctx, football.Season{
		SeasonID: 255711, CompetitionID: 17, Name: "Qatar 2022", Abbreviation: "FWC 2022",
		StartDate: time.Date(2022, 11, 20, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2022, 12, 18, 0, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatal(err)
	}
}
