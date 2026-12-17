package team

import (
	"context"
	"errors"
	"testing"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	fakeTeamLister struct {
		filter football.TeamFilter
		teams  []football.Team
	}
)

func (f *fakeTeamLister) ListTeams(_ context.Context, filter football.TeamFilter) ([]football.Team, error) {
	f.filter = filter

	return f.teams, nil
}

func TestListStoredTeams_Execute(t *testing.T) {
	t.Parallel()

	male := football.Male
	national := football.National
	mainAge := football.Main
	repo := &fakeTeamLister{
		teams: []football.Team{
			{TeamID: 43922, Name: "Argentina", Gender: football.Male, Type: football.National, AgeType: football.Main},
		},
	}

	got, err := NewListStoredTeams(repo).Execute(t.Context(), football.TeamFilter{
		Gender:  &male,
		Type:    &national,
		AgeType: &mainAge,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(got) != 1 || got[0].TeamID != 43922 {
		t.Errorf("teams = %+v, want [Argentina]", got)
	}

	if repo.filter.Gender == nil || *repo.filter.Gender != football.Male {
		t.Errorf("filter.Gender = %v, want Male", repo.filter.Gender)
	}

	if repo.filter.Type == nil || *repo.filter.Type != football.National {
		t.Errorf("filter.Type = %v, want National", repo.filter.Type)
	}

	if repo.filter.AgeType == nil || *repo.filter.AgeType != football.Main {
		t.Errorf("filter.AgeType = %v, want Main", repo.filter.AgeType)
	}
}

func TestListStoredTeams_Execute_InvalidFilter(t *testing.T) {
	t.Parallel()

	unknownGender := football.UnknownGender
	invalidType := football.TeamType(99)
	unknownAge := football.UnknownAgeType
	invalidAge := football.AgeType(99)

	tests := []struct {
		name   string
		filter football.TeamFilter
	}{
		{"invalid gender", football.TeamFilter{Gender: &unknownGender}},
		{"invalid type", football.TeamFilter{Type: &invalidType}},
		{"unknown age type", football.TeamFilter{AgeType: &unknownAge}},
		{"out-of-range age type", football.TeamFilter{AgeType: &invalidAge}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := NewListStoredTeams(&fakeTeamLister{}).Execute(t.Context(), tt.filter)
			if !errors.Is(err, apperr.ErrInvalidInput) {
				t.Errorf("err = %v, want ErrInvalidInput", err)
			}
		})
	}
}
