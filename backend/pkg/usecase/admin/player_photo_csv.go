package admin

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
	"almanaque/pkg/job"
)

const (
	// utf8BOM is what Excel writes at the start of a CSV.
	utf8BOM = "\ufeff"
)

var (
	// playerPhotoColumns are the columns of the CSV, in any order.
	playerPhotoColumns = []string{"player_id", "image_url", "source_url", "author", "license", "license_url"}

	// playerPhotoHosts are the only ones a photo is downloaded from, the ones of
	// Wikimedia Commons, and playerPhotoPageHosts the only ones its page is on.
	playerPhotoHosts     = []string{"upload.wikimedia.org", "thumb.wikimedia.org"}
	playerPhotoPageHosts = []string{"commons.wikimedia.org"}
)

// parsePlayerPhotos reads a CSV of photo sources (tools/player-metadata/photos.csv).
// Any row that is wrong refuses the file, with an error wrapping
// apperr.ErrInvalidInput that says the line.
func parsePlayerPhotos(file io.Reader) ([]job.PlayerPhotoSource, error) {
	buffered := bufio.NewReader(file)
	if start, _ := buffered.Peek(len(utf8BOM)); string(start) == utf8BOM {
		_, _ = buffered.Discard(len(utf8BOM))
	}

	reader := csv.NewReader(buffered)

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("%w: read the header: %w", apperr.ErrInvalidInput, err)
	}

	for _, column := range playerPhotoColumns {
		if !slices.Contains(header, column) {
			return nil, fmt.Errorf("%w: the file has no column %q, want %s", apperr.ErrInvalidInput, column, strings.Join(playerPhotoColumns, ","))
		}
	}

	var sources []job.PlayerPhotoSource

	seen := map[uint]bool{}

	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, fmt.Errorf("%w: %w", apperr.ErrInvalidInput, err)
		}

		row := make(map[string]string, len(header))
		for i, column := range header {
			row[column] = strings.TrimSpace(record[i])
		}

		source, err := parsePlayerPhoto(row)
		if err == nil && seen[source.PlayerID] {
			err = fmt.Errorf("player %d appears twice", source.PlayerID)
		}

		if err != nil {
			line, _ := reader.FieldPos(0)

			return nil, fmt.Errorf("%w: line %d: %w", apperr.ErrInvalidInput, line, err)
		}

		seen[source.PlayerID] = true
		sources = append(sources, source)
	}

	if len(sources) == 0 {
		return nil, fmt.Errorf("%w: the file has no players", apperr.ErrInvalidInput)
	}

	return sources, nil
}

// parsePlayerPhoto reads one row. With no image_url, the rest of it is ignored.
func parsePlayerPhoto(row map[string]string) (job.PlayerPhotoSource, error) {
	for _, column := range playerPhotoColumns {
		if !utf8.ValidString(row[column]) || strings.Contains(row[column], "\x00") {
			return job.PlayerPhotoSource{}, fmt.Errorf("%s is not UTF-8 text", column)
		}
	}

	playerID, err := strconv.ParseUint(row["player_id"], 10, 63)
	if err != nil || playerID == 0 {
		return job.PlayerPhotoSource{}, fmt.Errorf("player_id %q is not an ID", row["player_id"])
	}

	source := job.PlayerPhotoSource{PlayerID: uint(playerID)}
	if row["image_url"] == "" {
		return source, nil
	}

	if !isURL(row["image_url"], playerPhotoHosts, "https") {
		return source, fmt.Errorf("image_url %q is not an https address on %s", row["image_url"], strings.Join(playerPhotoHosts, " or "))
	}

	if !isURL(row["source_url"], playerPhotoPageHosts, "https") {
		return source, fmt.Errorf("source_url %q is not an https address on %s", row["source_url"], strings.Join(playerPhotoPageHosts, " or "))
	}

	if row["license"] == "" {
		return source, errors.New("license is empty")
	}

	if row["license_url"] != "" && !isURL(row["license_url"], nil, "https", "http") {
		return source, fmt.Errorf("license_url %q is not a web address", row["license_url"])
	}

	source.URL = row["image_url"]
	source.Credit = football.PhotoCredit{
		Author:     row["author"],
		SourceURL:  row["source_url"],
		License:    row["license"],
		LicenseURL: row["license_url"],
	}

	return source, nil
}

// isURL reports whether raw is an address of one of the schemes and hosts, or of
// any host when there are none.
func isURL(raw string, hosts []string, schemes ...string) bool {
	parsed, err := url.Parse(raw)

	return err == nil && slices.Contains(schemes, parsed.Scheme) && parsed.Host != "" && parsed.User == nil &&
		(len(hosts) == 0 || slices.Contains(hosts, parsed.Host))
}
