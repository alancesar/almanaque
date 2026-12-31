package admin

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
	"almanaque/pkg/job"
)

const (
	stadiumsHeader = "stadium_id,stadium,capacity,opened_year,latitude,longitude,image_url,source_url,author,license,license_url\n"
	stadiumRow     = "7,Lusail,88966,2021,25.42,51.49,https://upload.wikimedia.org/a.jpg,https://en.wikipedia.org/wiki/File:A.jpg,Ana,CC0,\n"
)

func TestImportStadiums(t *testing.T) {
	t.Parallel()

	repo, pub := &fakePhotoRepo{}, &fakePhotoPublisher{}

	got, err := NewImportStadiums(repo, pub).Execute(t.Context(), strings.NewReader(stadiumsHeader+stadiumRow+"8,,,,,,,,,,\n"))
	if err != nil || got.Stadiums != 2 || got.Run.RunID != 1 {
		t.Fatalf("got = %+v, %v, want 2 stadiums on run 1", got, err)
	}

	want := []job.StadiumMetadata{
		{
			StadiumID: 7, Capacity: 88966, OpenedYear: 2021, Location: &football.Location{Latitude: 25.42, Longitude: 51.49},
			PhotoURL: "https://upload.wikimedia.org/a.jpg",
			Credit:   football.PhotoCredit{Author: "Ana", SourceURL: "https://en.wikipedia.org/wiki/File:A.jpg", License: "CC0"},
		},
		{StadiumID: 8},
	}
	if !reflect.DeepEqual(repo.saved, want) {
		t.Errorf("saved = %+v, want %+v", repo.saved, want)
	}

	if fmt.Sprint(pub.published) != "[[1 0 0]]" {
		t.Errorf("published = %v, want run 1 for every stadium", pub.published)
	}
}

// The files the owner uploads have to be accepted as they are.
func TestImport_RepositoryFiles(t *testing.T) {
	t.Parallel()

	stadiums, err := os.Open("../../../../tools/stadium-metadata/stadiums.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stadiums.Close() }()

	if got, err := NewImportStadiums(&fakePhotoRepo{}, &fakePhotoPublisher{}).Execute(t.Context(), stadiums); err != nil || got.Stadiums != 214 {
		t.Errorf("stadiums.csv = %+v, %v, want 214 stadiums", got, err)
	}

	players, err := os.Open("../../../../tools/player-metadata/players.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = players.Close() }()

	if got, err := NewImportPlayerNames(&fakeNamesRepo{}).Execute(t.Context(), players); err != nil || got.Players != 11744 {
		t.Errorf("players.csv = %+v, %v, want 11744 players", got, err)
	}
}

func TestImportStadiums_RefusesTheFile(t *testing.T) {
	t.Parallel()

	for name, tt := range map[string]struct{ old, bad, want string }{
		"bad ID":             {"7,Lusail", "x,Lusail", "stadium_id"},
		"no capacity":        {"88966", "0", "capacity"},
		"year out of range":  {"2021", "20211", "opened_year"},
		"half a location":    {"51.49", "", "coordinates"},
		"latitude too high":  {"25.42", "95", "coordinates"},
		"not a number":       {"25.42", "NaN", "coordinates"},
		"image elsewhere":    {"upload.wikimedia.org", "evil.test", "image_url"},
		"image with no page": {"https://en.wikipedia.org/wiki/File:A.jpg", "", "source_url"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			repo := &fakePhotoRepo{}

			_, err := NewImportStadiums(repo, &fakePhotoPublisher{}).Execute(t.Context(),
				strings.NewReader(stadiumsHeader+strings.Replace(stadiumRow, tt.old, tt.bad, 1)))
			if !errors.Is(err, apperr.ErrInvalidInput) || !strings.Contains(err.Error(), "line 2: ") || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want invalid input about %q", err, tt.want)
			}

			if repo.created != nil || repo.saved != nil {
				t.Error("a refused file changed something")
			}
		})
	}
}

func TestImportStadiums_Fails(t *testing.T) {
	t.Parallel()

	failure := errors.New("down")

	for name, tt := range map[string]struct {
		repo   *fakePhotoRepo
		pub    *fakePhotoPublisher
		want   error
		closed int
	}{
		"a run still active": {&fakePhotoRepo{createErr: apperr.ErrConflict}, &fakePhotoPublisher{}, apperr.ErrConflict, 0},
		"the database":       {&fakePhotoRepo{saveErr: failure}, &fakePhotoPublisher{}, failure, 1},
		"the broker":         {&fakePhotoRepo{}, &fakePhotoPublisher{err: failure}, failure, 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if _, err := NewImportStadiums(tt.repo, tt.pub).Execute(t.Context(), strings.NewReader(stadiumsHeader+stadiumRow)); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}

			if len(tt.repo.finished) != tt.closed {
				t.Errorf("finished = %+v, want %d closed run", tt.repo.finished, tt.closed)
			}
		})
	}
}
