package usecase

import (
	"context"
	"testing"

	"fifa-dataset/pkg/football"
)

type (
	fakeCompetitionClient struct {
		comp  football.Competition
		calls int
	}

	fakeCompetitionRepo struct {
		stored map[uint]football.Competition
	}

	fakeStadiumClient struct {
		stadiums  []football.Stadium
		cityCalls []uint
	}

	fakeStadiumRepo struct {
		cities        map[uint]football.City
		savedStadiums []football.Stadium
	}

	fakeSquadClient struct {
		squads    []football.Squad
		teamCalls []uint
	}

	fakeSquadRepo struct {
		teams             map[uint]football.Team
		savedPlayers      []football.Player
		savedSquadPlayers []football.SquadPlayer
	}
)

func (f *fakeCompetitionClient) GetCompetition(_ context.Context, _ uint) (football.Competition, error) {
	f.calls++
	return f.comp, nil
}

func (f *fakeCompetitionRepo) GetCompetitionByID(_ context.Context, id uint) (football.Competition, error) {
	c, ok := f.stored[id]
	if !ok {
		return football.Competition{}, football.ErrRecordNotFound
	}

	return c, nil
}

func (f *fakeCompetitionRepo) SaveCompetition(_ context.Context, c football.Competition) error {
	if f.stored == nil {
		f.stored = make(map[uint]football.Competition)
	}

	f.stored[c.CompetitionID] = c

	return nil
}

func (f *fakeStadiumClient) GetStadiumsBySeasonID(_ context.Context, _ uint) ([]football.Stadium, error) {
	return f.stadiums, nil
}

func (f *fakeStadiumClient) GetCity(_ context.Context, cityID uint) (football.City, error) {
	f.cityCalls = append(f.cityCalls, cityID)
	return football.City{CityID: cityID, Name: "City"}, nil
}

func (f *fakeStadiumRepo) GetCityByID(_ context.Context, cityID uint) (football.City, error) {
	c, ok := f.cities[cityID]
	if !ok {
		return football.City{}, football.ErrRecordNotFound
	}

	return c, nil
}

func (f *fakeStadiumRepo) SaveCity(_ context.Context, city football.City) error {
	if f.cities == nil {
		f.cities = make(map[uint]football.City)
	}

	f.cities[city.CityID] = city

	return nil
}

func (f *fakeStadiumRepo) SaveStadiums(_ context.Context, stadiums []football.Stadium) error {
	f.savedStadiums = append(f.savedStadiums, stadiums...)
	return nil
}

func (f *fakeSquadClient) GetSquads(_ context.Context, _, _ uint) ([]football.Squad, error) {
	return f.squads, nil
}

func (f *fakeSquadClient) GetTeam(_ context.Context, teamID uint) (football.Team, error) {
	f.teamCalls = append(f.teamCalls, teamID)
	return football.Team{TeamID: teamID, Name: "Team"}, nil
}

func (f *fakeSquadRepo) GetTeamByID(_ context.Context, teamID uint) (football.Team, error) {
	team, ok := f.teams[teamID]
	if !ok {
		return football.Team{}, football.ErrRecordNotFound
	}

	return team, nil
}

func (f *fakeSquadRepo) SaveTeam(_ context.Context, team football.Team) error {
	if f.teams == nil {
		f.teams = make(map[uint]football.Team)
	}

	f.teams[team.TeamID] = team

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

func TestFetchCompetition_ChecksRepositoryBeforeFIFA(t *testing.T) {
	t.Parallel()

	c := &fakeCompetitionClient{comp: football.Competition{CompetitionID: 17, Name: "FIFA World Cup"}}
	r := &fakeCompetitionRepo{stored: map[uint]football.Competition{17: {CompetitionID: 17}}}

	if err := NewFetchCompetition(c, r).Execute(t.Context(), 17); err != nil {
		t.Fatal(err)
	}

	if c.calls != 0 {
		t.Errorf("GetCompetition calls = %d, want 0 when already stored", c.calls)
	}
}

func TestFetchStadiums_ChecksCitiesBeforeFIFAAndSavesInBulk(t *testing.T) {
	t.Parallel()

	c := &fakeStadiumClient{
		stadiums: []football.Stadium{
			{StadiumID: 1, CityID: 100},
			{StadiumID: 2, CityID: 100}, // duplicate city in same season
			{StadiumID: 3, CityID: 200}, // already stored in DB
			{StadiumID: 4, CityID: 0},   // null city
		},
	}
	r := &fakeStadiumRepo{
		cities: map[uint]football.City{200: {CityID: 200, Name: "Existing"}},
	}

	if err := NewFetchStadiums(c, r, fakeChainEventPublisher{}).Execute(t.Context(), football.Season{SeasonID: 1}); err != nil {
		t.Fatal(err)
	}

	if len(c.cityCalls) != 1 || c.cityCalls[0] != 100 {
		t.Errorf("GetCity calls = %v, want only [100]", c.cityCalls)
	}

	if len(r.savedStadiums) != 4 {
		t.Errorf("savedStadiums = %d, want 4", len(r.savedStadiums))
	}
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

	if err := NewFetchSquads(c, r, fakeChainEventPublisher{}).Execute(t.Context(), football.Season{CompetitionID: 17, SeasonID: 1}); err != nil {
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
