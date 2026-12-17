package season_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"almanaque/internal/handler"
	"almanaque/internal/handler/season"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	fakeVisibility struct {
		hidden map[uint]bool
	}

	fakeOverview struct {
		seasonID uint
		err      error
	}

	fakeTopScorers struct{}

	fakeTopAssists struct{}

	fakeTopAttempts struct{}

	fakeTopCards struct{}

	fakeTopSavers struct{}

	fakeAwards struct{}

	fakeStandings struct{}

	fakeThirdPlace struct{}

	fakeBracket struct{}

	fakeTeams struct{}

	fakeStadiums struct{}

	fakeProbabilities struct{}

	fakeMatches struct {
		filter football.MatchFilter
	}

	fakePlayerRankings struct{}

	fakeTeamRankings struct{}

	fakeTeamProfiles struct{}

	fakePowerRanking struct{}
)

func (f *fakeOverview) Execute(_ context.Context, seasonID uint) (football.SeasonOverview, error) {
	f.seasonID = seasonID
	return football.SeasonOverview{Season: football.Season{SeasonID: seasonID}}, f.err
}

func (fakePlayerRankings) Execute(_ context.Context, _ uint, metric string) (football.PlayerStatRanking, error) {
	if _, ok := football.ParseStatMetric(metric); !ok {
		return football.PlayerStatRanking{}, apperr.ErrInvalidInput
	}

	return football.PlayerStatRanking{Metric: metric, Unit: football.UnitCount, Entries: []football.PlayerStatRankingEntry{}}, nil
}

func (fakeTeamRankings) Execute(_ context.Context, _ uint, metric string) (football.TeamStatRanking, error) {
	if _, ok := football.ParseTeamStatMetric(metric); !ok {
		return football.TeamStatRanking{}, apperr.ErrInvalidInput
	}

	return football.TeamStatRanking{Metric: metric, Unit: football.UnitCount, Entries: []football.TeamStatRankingEntry{}}, nil
}

func (fakeTeamProfiles) Execute(context.Context, uint) ([]football.TeamProfile, error) {
	return nil, nil
}

func (fakePowerRanking) Execute(_ context.Context, _ uint, category string) (football.SeasonPowerRanking, error) {
	if category != "" && !football.IsPowerRankingCategory(category) {
		return football.SeasonPowerRanking{}, apperr.ErrInvalidInput
	}

	return football.SeasonPowerRanking{Category: category, Entries: []football.SeasonPowerRankingEntry{}}, nil
}

func (f fakeVisibility) Visible(_ context.Context, seasonID uint) (bool, error) {
	return !f.hidden[seasonID], nil
}

func (fakeTopScorers) Execute(context.Context, uint) ([]football.TopScorerEntry, error) {
	return nil, nil
}

func (fakeTopAssists) Execute(context.Context, uint) ([]football.TopAssistEntry, error) {
	return nil, nil
}

func (fakeTopAttempts) Execute(context.Context, uint) ([]football.TopAttemptEntry, error) {
	return nil, nil
}

func (fakeTopCards) Execute(context.Context, uint) ([]football.TopCardEntry, error) {
	return nil, nil
}

func (fakeTopSavers) Execute(context.Context, uint) ([]football.TopSaverEntry, error) {
	return nil, nil
}

func (fakeAwards) Execute(context.Context, uint) ([]football.AwardEntry, error) {
	return nil, nil
}

func (fakeStandings) Execute(context.Context, uint) ([]football.GroupStanding, error) {
	return nil, nil
}

func (fakeThirdPlace) Execute(context.Context, uint) ([]football.ThirdPlaceEntry, error) {
	return nil, nil
}

func (fakeBracket) Execute(context.Context, uint) ([]football.KnockoutStage, error) {
	return nil, nil
}

func (fakeTeams) Execute(context.Context, uint) ([]football.SeasonTeam, error) {
	return nil, nil
}

func (fakeStadiums) Execute(context.Context, uint) ([]football.StadiumSummary, error) {
	return nil, nil
}

func (fakeProbabilities) Execute(context.Context, uint) ([]football.MatchProbability, error) {
	return nil, nil
}

func (f *fakeMatches) Execute(_ context.Context, filter football.MatchFilter) ([]football.MatchEntry, error) {
	f.filter = filter
	return nil, nil
}

func TestHandler_Overview(t *testing.T) {
	t.Parallel()

	t.Run("serves the overview", func(t *testing.T) {
		t.Parallel()

		overview := &fakeOverview{}
		rec := get(t, newServer(overview, &fakeMatches{}), "/255711/overview")

		if rec.Code != http.StatusOK || overview.seasonID != 255711 {
			t.Fatalf("status = %d, seasonID = %d", rec.Code, overview.seasonID)
		}

		if !strings.Contains(rec.Body.String(), `"season_id":255711`) {
			t.Errorf("body = %s", rec.Body.String())
		}
	})

	t.Run("maps not found to 404", func(t *testing.T) {
		t.Parallel()

		rec := get(t, newServer(&fakeOverview{err: apperr.ErrRecordNotFound}, &fakeMatches{}), "/1/overview")
		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})

	t.Run("maps a bad id to 400", func(t *testing.T) {
		t.Parallel()

		rec := get(t, newServer(&fakeOverview{}, &fakeMatches{}), "/abc/overview")
		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", rec.Code)
		}
	})

	t.Run("maps other errors to 500", func(t *testing.T) {
		t.Parallel()

		rec := get(t, newServer(&fakeOverview{err: errors.New("boom")}, &fakeMatches{}), "/1/overview")
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", rec.Code)
		}
	})
}

func TestHandler_Lists_RenderEmptyArray(t *testing.T) {
	t.Parallel()

	for _, path := range []string{
		"top-scorers", "top-assists", "top-attempts", "top-cards", "top-savers", "awards",
		"standings", "third-place", "bracket", "matches", "teams", "stadiums", "probabilities",
	} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			rec := get(t, newServer(&fakeOverview{}, &fakeMatches{}), "/1/"+path)
			if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusOK || got != "[]" {
				t.Errorf("status = %d, body = %s", rec.Code, got)
			}
		})
	}
}

func TestHandler_Matches_Filter(t *testing.T) {
	t.Parallel()

	stage, team := uint(7), uint(0)

	tests := []struct {
		name   string
		target string
		want   football.MatchFilter
		status int
	}{
		{"season only", "/255711/matches", football.MatchFilter{SeasonID: 255711}, http.StatusOK},
		{
			"all filters, zero is a value",
			"/255711/matches?stage_id=7&group_id=3&team_id=0",
			football.MatchFilter{SeasonID: 255711, StageID: &stage, GroupID: new(uint(3)), TeamID: &team},
			http.StatusOK,
		},
		{"bad filter", "/255711/matches?team_id=x", football.MatchFilter{}, http.StatusBadRequest},
		{
			"status",
			"/255711/matches?status=ToBePlayed",
			football.MatchFilter{SeasonID: 255711, Status: new(football.MatchStatusToBePlayed)},
			http.StatusOK,
		},
		{"bad status", "/255711/matches?status=soon", football.MatchFilter{}, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			matches := &fakeMatches{}
			rec := get(t, newServer(&fakeOverview{}, matches), tt.target)

			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}

			if !reflect.DeepEqual(matches.filter, tt.want) {
				t.Errorf("filter = %+v, want %+v", matches.filter, tt.want)
			}
		})
	}
}

func TestHandler_TeamsAndStadiums_BadID(t *testing.T) {
	t.Parallel()

	for _, path := range []string{"top-assists", "top-attempts", "top-cards", "top-savers", "awards", "teams", "stadiums", "probabilities"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			rec := get(t, newServer(&fakeOverview{}, &fakeMatches{}), "/abc/"+path)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", rec.Code)
			}
		})
	}
}

func TestHandler_PlayerRankings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		target string
		status int
	}{
		{"serves a known ranking", "/255711/player-rankings/xg", http.StatusOK},
		{"maps an unknown ranking to 400", "/255711/player-rankings/aura", http.StatusBadRequest},
		{"maps a bad season id to 400", "/abc/player-rankings/xg", http.StatusBadRequest},
		{"hides a hidden season", "/289120/player-rankings/xg", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := get(t, newServerHiding(&fakeOverview{}, &fakeMatches{}, 289120), tt.target)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}
		})
	}
}

func TestHandler_TeamRankings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		target string
		status int
	}{
		{"serves a known ranking", "/255711/team-rankings/possession", http.StatusOK},
		{"maps an unknown ranking to 400", "/255711/team-rankings/aura", http.StatusBadRequest},
		{"maps a bad season id to 400", "/abc/team-rankings/xg", http.StatusBadRequest},
		{"hides a hidden season", "/289120/team-rankings/xg", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := get(t, newServerHiding(&fakeOverview{}, &fakeMatches{}, 289120), tt.target)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}
		})
	}
}

func TestHandler_TeamProfiles(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		target string
		status int
	}{
		{"serves the profiles", "/255711/team-profiles", http.StatusOK},
		{"maps a bad season id to 400", "/abc/team-profiles", http.StatusBadRequest},
		{"hides a hidden season", "/289120/team-profiles", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := get(t, newServerHiding(&fakeOverview{}, &fakeMatches{}, 289120), tt.target)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}

			if tt.status == http.StatusOK && strings.TrimSpace(rec.Body.String()) != "[]" {
				t.Fatalf("body = %q, want an empty list, not null", rec.Body.String())
			}
		})
	}
}

func TestHandler_PowerRanking(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		target string
		status int
	}{
		{"serves the default category", "/285023/power-ranking", http.StatusOK},
		{"serves a given category", "/285023/power-ranking?category=defensive", http.StatusOK},
		{"maps an unknown category to 400", "/285023/power-ranking?category=aura", http.StatusBadRequest},
		{"hides a hidden season", "/289120/power-ranking", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := get(t, newServerHiding(&fakeOverview{}, &fakeMatches{}, 289120), tt.target)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}
		})
	}
}

func TestHandler_HiddenSeason(t *testing.T) {
	t.Parallel()

	const hiddenID = 289120

	h := newServerHiding(&fakeOverview{}, &fakeMatches{}, hiddenID)

	for _, path := range []string{"overview", "top-scorers", "awards", "standings", "third-place", "bracket", "matches", "teams", "stadiums", "probabilities"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			if rec := get(t, h, "/289120/"+path); rec.Code != http.StatusNotFound {
				t.Errorf("hidden season status = %d, want 404", rec.Code)
			}

			if rec := get(t, h, "/255711/"+path); rec.Code != http.StatusOK {
				t.Errorf("visible season status = %d, want 200", rec.Code)
			}
		})
	}
}

func newServer(overview *fakeOverview, matches *fakeMatches) http.Handler {
	return newServerHiding(overview, matches)
}

func newServerHiding(overview *fakeOverview, matches *fakeMatches, hidden ...uint) http.Handler {
	visibility := fakeVisibility{hidden: map[uint]bool{}}
	for _, id := range hidden {
		visibility.hidden[id] = true
	}

	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))

	return season.NewHandler(responder, visibility, season.Usecases{
		Overview:       overview,
		TopScorers:     fakeTopScorers{},
		TopAssists:     fakeTopAssists{},
		TopAttempts:    fakeTopAttempts{},
		TopCards:       fakeTopCards{},
		TopSavers:      fakeTopSavers{},
		Awards:         fakeAwards{},
		Standings:      fakeStandings{},
		ThirdPlace:     fakeThirdPlace{},
		Bracket:        fakeBracket{},
		Matches:        matches,
		Teams:          fakeTeams{},
		Stadiums:       fakeStadiums{},
		PlayerRankings: fakePlayerRankings{},
		TeamRankings:   fakeTeamRankings{},
		TeamProfiles:   fakeTeamProfiles{},
		PowerRanking:   fakePowerRanking{},
		Probabilities:  fakeProbabilities{},
	}).Routes()
}

func get(t *testing.T, h http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))

	return rec
}
