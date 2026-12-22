package team_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"almanaque/internal/handler"
	"almanaque/internal/handler/team"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	fakeVisibility struct {
		hidden map[uint]bool
	}

	fakeLister struct {
		filter football.TeamFilter
	}

	fakeGetter struct{}

	fakeSquad struct {
		teamID, seasonID uint
	}

	fakeHeadToHead struct {
		filter football.HeadToHeadFilter
	}

	fakeInternational struct {
		teamID, opponentID uint
		limit              *uint
		err                error
	}

	fakeSummaries struct{}

	fakeHistory struct{}

	fakeCoaches struct {
		teamID, seasonID uint
	}
)

func (f *fakeCoaches) Execute(_ context.Context, teamID, seasonID uint) ([]football.Coach, error) {
	f.teamID, f.seasonID = teamID, seasonID

	return nil, nil
}

func (fakeSummaries) Execute(context.Context, uint) ([]football.TeamSummary, error) {
	return []football.TeamSummary{}, nil
}

func (fakeHistory) Execute(context.Context, uint, uint) (football.TeamHistory, error) {
	return football.TeamHistory{}, nil
}

func (f *fakeLister) Execute(_ context.Context, filter football.TeamFilter) ([]football.Team, error) {
	f.filter = filter
	return []football.Team{}, nil
}

func (fakeGetter) Execute(context.Context, uint) (football.Team, error) {
	return football.Team{}, nil
}

func (f fakeVisibility) Visible(_ context.Context, seasonID uint) (bool, error) {
	return !f.hidden[seasonID], nil
}

func (f *fakeSquad) Execute(_ context.Context, teamID, seasonID uint) (football.Squad, error) {
	f.teamID, f.seasonID = teamID, seasonID
	return football.Squad{}, nil
}

func (f *fakeHeadToHead) Execute(_ context.Context, filter football.HeadToHeadFilter) (football.HeadToHead, error) {
	f.filter = filter
	return football.HeadToHead{}, nil
}

func (f *fakeInternational) Execute(_ context.Context, teamAID, teamBID uint, limit *uint) (football.InternationalHeadToHead, error) {
	f.teamID, f.opponentID, f.limit = teamAID, teamBID, limit

	return football.InternationalHeadToHead{}, f.err
}

func TestHandler_Routes(t *testing.T) {
	t.Parallel()

	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))

	tests := []struct {
		target string
		status int
	}{
		{"/", http.StatusOK},
		{"/?gender=1&type=1&age_type=7", http.StatusOK},
		{"/?gender=x", http.StatusBadRequest},
		{"/?type=x", http.StatusBadRequest},
		{"/?age_type=x", http.StatusBadRequest},
		{"/1903518", http.StatusOK},
		{"/1903518/seasons/255711/squad", http.StatusOK},
		{"/43924/head-to-head/43922", http.StatusOK},
		{"/43924/head-to-head/43922?limit=5&competition_id=17", http.StatusOK},
		{"/summaries?competition_id=17", http.StatusOK},
		{"/summaries", http.StatusBadRequest},
		{"/summaries?competition_id=x", http.StatusBadRequest},
		{"/43924/history?competition_id=17", http.StatusOK},
		{"/43924/history", http.StatusBadRequest},
		{"/x", http.StatusBadRequest},
		{"/1903518/seasons/x/squad", http.StatusBadRequest},
		{"/43924/head-to-head/x", http.StatusBadRequest},
		{"/43924/head-to-head/43922?limit=x", http.StatusBadRequest},
		{"/43924/head-to-head/43922?competition_id=x", http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			t.Parallel()

			h := team.NewHandler(responder, fakeVisibility{hidden: map[uint]bool{289120: true}}, &fakeLister{}, fakeGetter{}, &fakeSquad{}, &fakeHeadToHead{}, fakeSummaries{}, fakeHistory{}).Routes()
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.target, nil))

			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
		})
	}
}

func TestHandler_List_PassesFilter(t *testing.T) {
	t.Parallel()

	lister := &fakeLister{}
	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))

	team.NewHandler(responder, fakeVisibility{hidden: map[uint]bool{289120: true}}, lister, fakeGetter{}, &fakeSquad{}, &fakeHeadToHead{}, fakeSummaries{}, fakeHistory{}).Routes().
		ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/?gender=1&type=0&age_type=7", nil))

	if lister.filter.Gender == nil || *lister.filter.Gender != football.Male {
		t.Errorf("gender = %v, want Male", lister.filter.Gender)
	}

	if lister.filter.Type == nil || *lister.filter.Type != football.Club {
		t.Errorf("type = %v, want Club", lister.filter.Type)
	}

	if lister.filter.AgeType == nil || *lister.filter.AgeType != football.Main {
		t.Errorf("age_type = %v, want Main", lister.filter.AgeType)
	}
}

func TestHandler_InternationalHeadToHead(t *testing.T) {
	t.Parallel()

	const target = "/43924/head-to-head/43922/international"

	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
	get := func(international *fakeInternational, target string) int {
		rec := httptest.NewRecorder()
		team.NewHandler(responder, fakeVisibility{}, &fakeLister{}, fakeGetter{}, &fakeSquad{}, &fakeHeadToHead{}, fakeSummaries{}, fakeHistory{}).
			WithInternationalHeadToHead(international).Routes().
			ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))

		return rec.Code
	}

	international := &fakeInternational{}
	if code := get(international, target+"?limit=5"); code != http.StatusOK {
		t.Errorf("status = %d, want 200", code)
	}

	if international.teamID != 43924 || international.opponentID != 43922 || international.limit == nil || *international.limit != 5 {
		t.Errorf("asked for %+v, want 43924, 43922 and 5", international)
	}

	if code := get(&fakeInternational{}, target+"?limit=x"); code != http.StatusBadRequest {
		t.Errorf("bad limit status = %d, want 400", code)
	}

	if code := get(&fakeInternational{err: apperr.ErrUnavailable}, target); code != http.StatusBadGateway {
		t.Errorf("FIFA down status = %d, want 502", code)
	}
}

func TestHandler_Squad_PassesIDs(t *testing.T) {
	t.Parallel()

	squad := &fakeSquad{}
	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))

	team.NewHandler(responder, fakeVisibility{hidden: map[uint]bool{289120: true}}, &fakeLister{}, fakeGetter{}, squad, &fakeHeadToHead{}, fakeSummaries{}, fakeHistory{}).Routes().
		ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/1903518/seasons/255711/squad", nil))

	if squad.teamID != 1903518 || squad.seasonID != 255711 {
		t.Errorf("squad args = (%d, %d), want (1903518, 255711)", squad.teamID, squad.seasonID)
	}
}

func TestHandler_HeadToHead_PassesFilter(t *testing.T) {
	t.Parallel()

	h2h := &fakeHeadToHead{}
	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))

	team.NewHandler(responder, fakeVisibility{hidden: map[uint]bool{289120: true}}, &fakeLister{}, fakeGetter{}, &fakeSquad{}, h2h, fakeSummaries{}, fakeHistory{}).Routes().
		ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/43924/head-to-head/43922?limit=5&competition_id=17", nil))

	if h2h.filter.TeamAID != 43924 || h2h.filter.TeamBID != 43922 {
		t.Errorf("teams = (%d, %d), want (43924, 43922)", h2h.filter.TeamAID, h2h.filter.TeamBID)
	}

	if h2h.filter.CompetitionID == nil || *h2h.filter.CompetitionID != 17 {
		t.Errorf("competition_id = %v, want 17", h2h.filter.CompetitionID)
	}

	if h2h.filter.RecentLimit == nil || *h2h.filter.RecentLimit != 5 {
		t.Errorf("limit = %v, want 5", h2h.filter.RecentLimit)
	}
}

func TestHandler_Squad_HiddenSeason(t *testing.T) {
	t.Parallel()

	squad := &fakeSquad{}
	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
	rec := httptest.NewRecorder()

	team.NewHandler(responder, fakeVisibility{hidden: map[uint]bool{289120: true}}, &fakeLister{}, fakeGetter{}, squad, &fakeHeadToHead{}, fakeSummaries{}, fakeHistory{}).Routes().
		ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/1903518/seasons/289120/squad", nil))

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}

	if squad.teamID != 0 {
		t.Errorf("usecase ran for a hidden season (team %d)", squad.teamID)
	}
}

func TestHandler_Coaches_PassesIDsAndAnswersAnEmptyList(t *testing.T) {
	t.Parallel()

	coaches := &fakeCoaches{}
	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
	rec := httptest.NewRecorder()

	team.NewHandler(responder, fakeVisibility{hidden: map[uint]bool{289120: true}}, &fakeLister{}, fakeGetter{}, &fakeSquad{}, &fakeHeadToHead{}, fakeSummaries{}, fakeHistory{}).
		WithCoaches(coaches).Routes().
		ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/1903518/seasons/255711/coaches", nil))

	if coaches.teamID != 1903518 || coaches.seasonID != 255711 {
		t.Errorf("coaches args = (%d, %d), want (1903518, 255711)", coaches.teamID, coaches.seasonID)
	}

	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("response = %d %q, want 200 []", rec.Code, rec.Body.String())
	}
}

func TestHandler_Coaches_HiddenSeasonIs404(t *testing.T) {
	t.Parallel()

	coaches := &fakeCoaches{}
	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
	rec := httptest.NewRecorder()

	team.NewHandler(responder, fakeVisibility{hidden: map[uint]bool{289120: true}}, &fakeLister{}, fakeGetter{}, &fakeSquad{}, &fakeHeadToHead{}, fakeSummaries{}, fakeHistory{}).
		WithCoaches(coaches).Routes().
		ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/1903518/seasons/289120/coaches", nil))

	if rec.Code != http.StatusNotFound || coaches.teamID != 0 {
		t.Errorf("code = %d, usecase called = %v, want 404 and not called", rec.Code, coaches.teamID != 0)
	}
}
