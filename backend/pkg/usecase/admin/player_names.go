package admin

import (
	"context"
	"errors"
	"io"

	"almanaque/pkg/job"
)

var (
	// playerNamesColumns are the columns of the CSV of names.
	playerNamesColumns = []string{"player_id", "fjelstul_id", "wikidata_id", "name", "short_name", "full_name"}
)

type (
	// PlayerNamesSaver stores the names of the players.
	PlayerNamesSaver interface {
		SavePlayerNames(ctx context.Context, names []job.PlayerNames) error
	}

	// ImportPlayerNames stores the names of a CSV.
	ImportPlayerNames struct {
		r PlayerNamesSaver
	}
)

// NewImportPlayerNames wires an ImportPlayerNames from its repository.
func NewImportPlayerNames(r PlayerNamesSaver) *ImportPlayerNames {
	return &ImportPlayerNames{r: r}
}

// Execute stores the names of the CSV (tools/player-metadata/players.csv). The
// players that are not in the file keep the ones they have, and every player keeps
// the photo. A file with anything wrong returns an error wrapping
// apperr.ErrInvalidInput and changes nothing.
func (uc ImportPlayerNames) Execute(ctx context.Context, file io.Reader) (job.PlayerNamesImport, error) {
	names, err := readCSV(file, playerNamesColumns, parsePlayerNames)
	if err != nil {
		return job.PlayerNamesImport{}, err
	}

	if err := uc.r.SavePlayerNames(ctx, names); err != nil {
		return job.PlayerNamesImport{}, err
	}

	return job.PlayerNamesImport{Players: uint(len(names))}, nil
}

func parsePlayerNames(row map[string]string) (uint, job.PlayerNames, error) {
	playerID, err := parseID(row, "player_id")
	if err == nil && row["name"] == "" {
		err = errors.New("name is empty")
	}

	return playerID, job.PlayerNames{
		PlayerID:   playerID,
		FjelstulID: row["fjelstul_id"],
		WikidataID: row["wikidata_id"],
		Name:       row["name"],
		ShortName:  row["short_name"],
		FullName:   row["full_name"],
	}, err
}
