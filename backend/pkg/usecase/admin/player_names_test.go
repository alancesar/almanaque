package admin

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"almanaque/pkg/apperr"
	"almanaque/pkg/job"
)

const (
	namesHeader = "player_id,fjelstul_id,wikidata_id,name,short_name,full_name\n"
)

type (
	fakeNamesRepo struct {
		saved []job.PlayerNames
		err   error
	}
)

func (f *fakeNamesRepo) SavePlayerNames(_ context.Context, names []job.PlayerNames) error {
	f.saved = names

	return f.err
}

func TestImportPlayerNames(t *testing.T) {
	t.Parallel()

	repo := &fakeNamesRepo{}

	got, err := NewImportPlayerNames(repo).Execute(t.Context(),
		strings.NewReader(namesHeader+"1,P-2,Q12897,Pelé,Pelé,Edson Arantes do Nascimento\n2,,,Danilo,,\n"))
	if err != nil || got.Players != 2 {
		t.Fatalf("got = %+v, %v, want 2 players", got, err)
	}

	want := []job.PlayerNames{
		{PlayerID: 1, FjelstulID: "P-2", WikidataID: "Q12897", Name: "Pelé", ShortName: "Pelé", FullName: "Edson Arantes do Nascimento"},
		{PlayerID: 2, Name: "Danilo"},
	}
	if !reflect.DeepEqual(repo.saved, want) {
		t.Errorf("saved = %+v, want %+v", repo.saved, want)
	}
}

func TestImportPlayerNames_Fails(t *testing.T) {
	t.Parallel()

	repo := &fakeNamesRepo{}
	for _, row := range []string{"1,,,,,\n", "x,,,Danilo,,\n", "1,,,Danilo,,\n1,,,Danilo,,\n"} {
		if _, err := NewImportPlayerNames(repo).Execute(t.Context(), strings.NewReader(namesHeader+row)); !errors.Is(err, apperr.ErrInvalidInput) {
			t.Errorf("%q: err = %v, want invalid input", row, err)
		}
	}

	if repo.saved != nil {
		t.Error("a refused file changed something")
	}

	failure := errors.New("down")
	if _, err := NewImportPlayerNames(&fakeNamesRepo{err: failure}).Execute(t.Context(), strings.NewReader(namesHeader+"1,,,Danilo,,\n")); !errors.Is(err, failure) {
		t.Errorf("err = %v, want %v", err, failure)
	}
}
