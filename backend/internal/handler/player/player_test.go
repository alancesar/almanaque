package player_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"almanaque/internal/handler"
	"almanaque/internal/handler/player"
	"almanaque/internal/playerphoto"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

type (
	fakeAwards struct{}

	fakeProfile struct {
		playerID uint
		credit   *football.PhotoCredit
		err      error
	}

	fakeSearch struct {
		query string
	}

	fakeStatistics struct {
		playerID uint
		stats    []football.PlayerSeasonStatistics
		err      error
	}
)

func (fakeAwards) Execute(context.Context) ([]football.AwardEntry, error) {
	return nil, nil
}

func (f *fakeProfile) Execute(_ context.Context, playerID uint) (football.PlayerProfile, error) {
	f.playerID = playerID
	return football.PlayerProfile{Player: football.Player{PlayerID: playerID}, PhotoCredit: f.credit}, f.err
}

func (f *fakeSearch) Execute(_ context.Context, query string) ([]football.Player, error) {
	f.query = query
	return nil, nil
}

func (f *fakeStatistics) Execute(_ context.Context, playerID uint) ([]football.PlayerSeasonStatistics, error) {
	f.playerID = playerID
	return f.stats, f.err
}

func TestHandler_Lists_RenderEmptyArray(t *testing.T) {
	t.Parallel()

	for _, target := range []string{"/awards", "/search?q=messi"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()

			rec := get(t, newServer(&fakeProfile{}, &fakeSearch{}, &fakeStatistics{}), target)
			if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusOK || got != "[]" {
				t.Errorf("status = %d, body = %s", rec.Code, got)
			}
		})
	}
}

func TestHandler_Search_PassesQuery(t *testing.T) {
	t.Parallel()

	search := &fakeSearch{}
	get(t, newServer(&fakeProfile{}, search, &fakeStatistics{}), "/search?q=mbapp%C3%A9")

	if search.query != "mbappé" {
		t.Errorf("query = %q, want mbappé", search.query)
	}
}

func TestHandler_Get(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		target string
		err    error
		status int
	}{
		{"serves the profile", "/389867", nil, http.StatusOK},
		{"maps not found to 404", "/1", apperr.ErrRecordNotFound, http.StatusNotFound},
		{"maps a bad id to 400", "/abc", nil, http.StatusBadRequest},
		{"maps other errors to 500", "/1", errors.New("boom"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			profile := &fakeProfile{err: tt.err}

			rec := get(t, newServer(profile, &fakeSearch{}, &fakeStatistics{}), tt.target)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}

			if tt.status == http.StatusOK && profile.playerID != 389867 {
				t.Errorf("playerID = %d, want 389867", profile.playerID)
			}
		})
	}
}

func TestHandler_Statistics(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		target string
		stats  *fakeStatistics
		status int
		body   string
	}{
		{"empty list renders an empty array", "/389867/statistics", &fakeStatistics{}, http.StatusOK, "[]"},
		{
			"serves the editions",
			"/389867/statistics",
			&fakeStatistics{stats: []football.PlayerSeasonStatistics{{SeasonID: 255711, Year: 2022}}},
			http.StatusOK,
			`"season_id":255711`,
		},
		{"maps a bad id to 400", "/abc/statistics", &fakeStatistics{}, http.StatusBadRequest, ""},
		{"maps other errors to 500", "/1/statistics", &fakeStatistics{err: errors.New("boom")}, http.StatusInternalServerError, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := get(t, newServer(&fakeProfile{}, &fakeSearch{}, tt.stats), tt.target)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}

			if !strings.Contains(rec.Body.String(), tt.body) {
				t.Errorf("body = %s, want it to contain %s", rec.Body.String(), tt.body)
			}
		})
	}
}

func TestHandler_Photo(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if err := os.WriteFile(playerphoto.Path(dir, 7), []byte("\x89PNG\r\n\x1a\nbody"), 0o600); err != nil {
		t.Fatal(err)
	}

	h := newPhotoServer(dir)

	rec := get(t, h, "/7/photo")
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "image/png") {
		t.Errorf("status = %d, content type = %q, want 200 image/png", rec.Code, rec.Header().Get("Content-Type"))
	}

	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=604800" {
		t.Errorf("Cache-Control = %q, want a week of public cache", got)
	}

	if !strings.HasSuffix(rec.Body.String(), "body") {
		t.Errorf("body = %q, want the stored bytes", rec.Body.String())
	}

	// no photo is the normal case (few editions have pictures), not an error
	for target, status := range map[string]int{"/8/photo": http.StatusNotFound, "/abc/photo": http.StatusBadRequest} {
		if rec := get(t, h, target); rec.Code != status {
			t.Errorf("%s status = %d, want %d", target, rec.Code, status)
		}
	}
}

// FIFA's picture wins over the one from Wikimedia Commons, and only the latter is
// credited: the credit has to be of the photo that is served.
func TestHandler_Photo_FallsBackToCommonsWithCredit(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	for path, body := range map[string]string{
		playerphoto.Path(dir, 1):        "fifa",
		playerphoto.CommonsPath(dir, 1): "commons",
		playerphoto.CommonsPath(dir, 2): "commons",
	} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	profile := &fakeProfile{credit: &football.PhotoCredit{Author: "Harry Pot", License: "CC0"}}
	h := player.NewHandler(newResponder(), fakeAwards{}, profile, &fakeSearch{}, &fakeStatistics{}).WithPhotos(dir).Routes()

	for _, tt := range []struct {
		name     string
		id       string
		photo    string
		credited bool
	}{
		{"FIFA's over Commons", "1", "fifa", false},
		{"Commons without FIFA's", "2", "commons", true},
		{"credit without a file", "3", "404 page not found\n", false},
	} {
		if got := get(t, h, "/"+tt.id+"/photo").Body.String(); got != tt.photo {
			t.Errorf("%s: photo = %q, want %q", tt.name, got, tt.photo)
		}

		if got := strings.Contains(get(t, h, "/"+tt.id).Body.String(), `"photo_credit":{"author":"Harry Pot"`); got != tt.credited {
			t.Errorf("%s: credited = %v, want %v", tt.name, got, tt.credited)
		}
	}

	// A picture from FIFA can take over at any time, and the credit goes with it.
	if got := get(t, h, "/2/photo").Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("Cache-Control = %q, want no-cache", got)
	}

	profile.credit = nil
	if rec := get(t, h, "/2/photo"); rec.Code != http.StatusNotFound {
		t.Errorf("a Commons photo with no credit: status = %d, want 404", rec.Code)
	}
}

// Without a photo directory the route is not mounted, like the team coaches.
func TestHandler_Photo_NotMountedWithoutDir(t *testing.T) {
	t.Parallel()

	if rec := get(t, newServer(&fakeProfile{}, &fakeSearch{}, &fakeStatistics{}), "/7/photo"); rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func newResponder() *handler.Responder {
	return handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func newServer(profile *fakeProfile, search *fakeSearch, stats *fakeStatistics) http.Handler {
	return player.NewHandler(newResponder(), fakeAwards{}, profile, search, stats).Routes()
}

func get(t *testing.T, h http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))

	return rec
}

func newPhotoServer(dir string) http.Handler {
	return player.NewHandler(newResponder(), fakeAwards{}, &fakeProfile{}, &fakeSearch{}, &fakeStatistics{}).WithPhotos(dir).Routes()
}
