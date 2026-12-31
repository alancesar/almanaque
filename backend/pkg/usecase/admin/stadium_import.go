package admin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"

	"almanaque/pkg/football"
	"almanaque/pkg/job"
)

const (
	// minOpenedYear and maxOpenedYear are the limits of stadium_metadata.
	minOpenedYear = 1850
	maxOpenedYear = 2100
)

var (
	// stadiumColumns are the columns of the CSV of stadiums.
	stadiumColumns = []string{
		"stadium_id", "capacity", "opened_year", "latitude", "longitude",
		"image_url", "source_url", "author", "license", "license_url",
	}
)

type (
	// StadiumImporter is what ImportStadiums needs to store the stadiums and record
	// the queued run.
	StadiumImporter interface {
		SaveStadiumMetadata(ctx context.Context, stadiums []job.StadiumMetadata) error
		// CreateStadiumPhotosRun records a run of every stadium when seasonID is
		// zero.
		CreateStadiumPhotosRun(ctx context.Context, seasonID uint) (job.Run, error)
		FinishStadiumPhotosRun(ctx context.Context, runID uint, result job.StadiumPhotosResult, failure string) error
	}

	// ImportStadiums stores the stadiums of a CSV and queues the download of their
	// photos for the worker.
	ImportStadiums struct {
		r StadiumImporter
		p StadiumPhotosDownloadPublisher
	}
)

// NewImportStadiums wires an ImportStadiums from its repository and command
// publisher.
func NewImportStadiums(r StadiumImporter, p StadiumPhotosDownloadPublisher) *ImportStadiums {
	return &ImportStadiums{r: r, p: p}
}

// Execute stores the stadiums of the CSV (tools/stadium-metadata/stadiums.csv) and
// queues the download of the photos not stored yet. The stadiums that are not in the
// file keep what they have. A file with anything wrong returns an error wrapping
// apperr.ErrInvalidInput and changes nothing; a stadium photos run still active, one
// wrapping apperr.ErrConflict.
func (uc ImportStadiums) Execute(ctx context.Context, file io.Reader) (job.StadiumsImport, error) {
	stadiums, err := readCSV(file, stadiumColumns, parseStadium)
	if err != nil {
		return job.StadiumsImport{}, err
	}

	// The run comes first so that no other is active while the sources change.
	run, err := uc.r.CreateStadiumPhotosRun(ctx, 0)
	if err != nil {
		return job.StadiumsImport{}, err
	}

	step := "store the stadiums: "
	if err = uc.r.SaveStadiumMetadata(ctx, stadiums); err == nil {
		step = "publish command: "
		err = uc.p.PublishStadiumPhotosDownloadRequested(ctx, run.RunID, 0, 0)
	}

	if err != nil {
		// Detached so that the run is closed even when ctx is the reason it failed;
		// otherwise the unique index would block every run.
		finishErr := uc.r.FinishStadiumPhotosRun(context.WithoutCancel(ctx), run.RunID, job.StadiumPhotosResult{}, step+err.Error())

		return job.StadiumsImport{}, errors.Join(err, finishErr)
	}

	return job.StadiumsImport{Run: run, Stadiums: uint(len(stadiums))}, nil
}

func parseStadium(row map[string]string) (uint, job.StadiumMetadata, error) {
	stadiumID, err := parseID(row, "stadium_id")
	if err != nil {
		return 0, job.StadiumMetadata{}, err
	}

	stadium := job.StadiumMetadata{StadiumID: stadiumID}

	if row["capacity"] != "" {
		if stadium.Capacity, err = parseID(row, "capacity"); err != nil {
			return 0, stadium, fmt.Errorf("capacity %q is not a number above zero", row["capacity"])
		}
	}

	if row["opened_year"] != "" {
		stadium.OpenedYear, err = parseID(row, "opened_year")
		if err != nil || stadium.OpenedYear < minOpenedYear || stadium.OpenedYear > maxOpenedYear {
			return 0, stadium, fmt.Errorf("opened_year %q is not a year from %d to %d", row["opened_year"], minOpenedYear, maxOpenedYear)
		}
	}

	if stadium.Location, err = parseLocation(row["latitude"], row["longitude"]); err != nil {
		return 0, stadium, err
	}

	stadium.PhotoURL, stadium.Credit, err = parsePhoto(row)

	return stadiumID, stadium, err
}

// parseLocation reads a pair of coordinates in degrees, nil when both are empty.
func parseLocation(latitude, longitude string) (*football.Location, error) {
	if latitude == "" && longitude == "" {
		return nil, nil //nolint:nilnil // a stadium can have no location, which is not an error
	}

	lat, latErr := strconv.ParseFloat(latitude, 64)
	lon, lonErr := strconv.ParseFloat(longitude, 64)

	// Written so that NaN is refused too.
	if latErr != nil || lonErr != nil || !(lat >= -90 && lat <= 90) || !(lon >= -180 && lon <= 180) {
		return nil, fmt.Errorf("latitude %q and longitude %q are not coordinates in degrees", latitude, longitude)
	}

	return &football.Location{Latitude: lat, Longitude: lon}, nil
}
