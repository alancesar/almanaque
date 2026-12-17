package team

import (
	"context"
	"testing"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	fakeSquadClient struct {
		squads    []football.Squad
		teamCalls []uint
	}

	fakeSquadRepo struct {
		teams             map[uint]football.Team
		savedPlayers      []football.Player
		savedSquadPlayers []football.SquadPlayer
	}

	fakeSquadPublisher struct{}
)

func (f *fakeSquadClient) GetSquads(_ context.Context, _, _ uint) ([]football.Squad, error) {
	return f.squads, nil
}

func (f *fakeSquadClient) GetTeam(_ context.Context, teamID uint) (football.Team, error) {
	f.teamCalls = append(f.teamCalls, teamID)
	return football.Team{TeamID: teamID, Name: "Team"}, nil
}

func (f *fakeSquadRepo) GetTeamByID(_ context.Context, teamID uint) (football.Team, error) {
	t, ok := f.teams[teamID]
	if !ok {
		return football.Team{}, apperr.ErrRecordNotFound
	}

	return t, nil
}

func (f *fakeSquadRepo) SaveTeam(_ context.Context, t football.Team) error {
	if f.teams == nil {
		f.teams = make(map[uint]football.Team)
	}

	f.teams[t.TeamID] = t

	return nil
}

func (f *fakeSquadRepo) SavePlayers(_ context.Context, players []football.Player) error {
	f.savedPlayers = append(f.savedPlayers, players...)
	return nil
}

func (f *fakeSquadRepo) SaveSquadPlayers(_ context.Context, squadPlayers []football.SquadPlayer) error {
	f.savedSquadPlayers = append(f.savedSquadPlayers, squadPlayers...)
	return nil
}

func (fakeSquadPublisher) PublishSquadsFetched(context.Context, football.Season) error {
	return nil
}

func TestFetchSquads_ChecksTeamsBeforeFIFAAndSavesInBulk(t *testing.T) {
	t.Parallel()

	c := &fakeSquadClient{
		squads: []football.Squad{
			{
				TeamID: 10, // already stored
				Players: []football.SquadPlayer{
					{TeamID: 10, SeasonID: 1, Player: football.Player{PlayerID: 1, Name: "P1"}},
					{TeamID: 10, SeasonID: 1, Player: football.Player{PlayerID: 2, Name: "P2"}},
				},
			},
			{
				TeamID: 20, // missing from DB
				Players: []football.SquadPlayer{
					{TeamID: 20, SeasonID: 1, Player: football.Player{PlayerID: 2, Name: "P2"}},
					{TeamID: 20, SeasonID: 1, Player: football.Player{PlayerID: 3, Name: "P3"}},
				},
			},
		},
	}
	r := &fakeSquadRepo{
		teams: map[uint]football.Team{10: {TeamID: 10, Name: "Existing"}},
	}

	if err := NewFetchSquads(c, r, fakeSquadPublisher{}).Execute(t.Context(), football.Season{CompetitionID: 17, SeasonID: 1}); err != nil {
		t.Fatal(err)
	}

	if len(c.teamCalls) != 1 || c.teamCalls[0] != 20 {
		t.Errorf("GetTeam calls = %v, want only [20]", c.teamCalls)
	}

	if len(r.savedPlayers) != 3 {
		t.Errorf("savedPlayers = %d, want 3 unique players", len(r.savedPlayers))
	}

	if len(r.savedSquadPlayers) != 4 {
		t.Errorf("savedSquadPlayers = %d, want 4", len(r.savedSquadPlayers))
	}
}
