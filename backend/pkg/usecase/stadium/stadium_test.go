package stadium

import (
	"context"
	"testing"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	fakeStadiumClient struct {
		stadiums  []football.Stadium
		cityCalls []uint
	}

	fakeStadiumRepo struct {
		cities        map[uint]football.City
		savedStadiums []football.Stadium
	}

	fakeStadiumPublisher struct{}
)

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
		return football.City{}, apperr.ErrRecordNotFound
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

func (fakeStadiumPublisher) PublishStadiumsFetched(context.Context, football.Season) error {
	return nil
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

	if err := NewFetchStadiums(c, r, fakeStadiumPublisher{}).Execute(t.Context(), football.Season{SeasonID: 1}); err != nil {
		t.Fatal(err)
	}

	if len(c.cityCalls) != 1 || c.cityCalls[0] != 100 {
		t.Errorf("GetCity calls = %v, want only [100]", c.cityCalls)
	}

	if len(r.savedStadiums) != 4 {
		t.Errorf("savedStadiums = %d, want 4", len(r.savedStadiums))
	}
}
