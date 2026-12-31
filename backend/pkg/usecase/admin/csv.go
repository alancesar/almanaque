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
)

const (
	// utf8BOM is what Excel writes at the start of a CSV.
	utf8BOM = "\ufeff"
)

var (
	// photoHosts are the only ones a photo is downloaded from, the ones of
	// Wikimedia.
	photoHosts = []string{"upload.wikimedia.org", "thumb.wikimedia.org"}

	// photoPageHosts are the only ones the page of a photo is on: a few free files
	// are in Wikipedia itself and not in Commons.
	photoPageHosts = []string{"commons.wikimedia.org", "en.wikipedia.org"}
)

// readCSV reads a CSV whose first line names its columns, in any order and with
// others besides the ones it must have, giving each row to parse, which returns the
// ID that no other row can have. Any row that is wrong refuses the file, with an
// error wrapping apperr.ErrInvalidInput that says the line.
func readCSV[T any](file io.Reader, columns []string, parse func(row map[string]string) (uint, T, error)) ([]T, error) {
	buffered := bufio.NewReader(file)
	if start, _ := buffered.Peek(len(utf8BOM)); string(start) == utf8BOM {
		_, _ = buffered.Discard(len(utf8BOM))
	}

	reader := csv.NewReader(buffered)

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("%w: read the header: %w", apperr.ErrInvalidInput, err)
	}

	for _, column := range columns {
		if !slices.Contains(header, column) {
			return nil, fmt.Errorf("%w: the file has no column %q, want %s", apperr.ErrInvalidInput, column, strings.Join(columns, ","))
		}
	}

	var values []T

	seen := map[uint]bool{}

	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, fmt.Errorf("%w: %w", apperr.ErrInvalidInput, err)
		}

		row, err := rowOf(header, record)

		var (
			id    uint
			value T
		)

		if err == nil {
			id, value, err = parse(row)
		}

		if err == nil && seen[id] {
			err = fmt.Errorf("%s %d appears twice", columns[0], id)
		}

		if err != nil {
			line, _ := reader.FieldPos(0)

			return nil, fmt.Errorf("%w: line %d: %w", apperr.ErrInvalidInput, line, err)
		}

		seen[id] = true
		values = append(values, value)
	}

	if len(values) == 0 {
		return nil, fmt.Errorf("%w: the file has no rows", apperr.ErrInvalidInput)
	}

	return values, nil
}

func rowOf(header, record []string) (map[string]string, error) {
	row := make(map[string]string, len(header))

	for i, column := range header {
		if !utf8.ValidString(record[i]) || strings.Contains(record[i], "\x00") {
			return nil, fmt.Errorf("%s is not UTF-8 text", column)
		}

		row[column] = strings.TrimSpace(record[i])
	}

	return row, nil
}

// parseID reads the ID in the column.
func parseID(row map[string]string, column string) (uint, error) {
	id, err := strconv.ParseUint(row[column], 10, 63)
	if err != nil || id == 0 {
		return 0, fmt.Errorf("%s %q is not an ID", column, row[column])
	}

	return uint(id), nil
}

// parsePhoto reads where a photo is downloaded from and its credit. With no
// image_url there is no photo, and the rest is ignored.
func parsePhoto(row map[string]string) (string, football.PhotoCredit, error) {
	if row["image_url"] == "" {
		return "", football.PhotoCredit{}, nil
	}

	credit := football.PhotoCredit{
		Author:     row["author"],
		SourceURL:  row["source_url"],
		License:    row["license"],
		LicenseURL: row["license_url"],
	}

	switch {
	case !isURL(row["image_url"], photoHosts, "https"):
		return "", credit, fmt.Errorf("image_url %q is not an https address on %s", row["image_url"], strings.Join(photoHosts, " or "))
	case !isURL(credit.SourceURL, photoPageHosts, "https"):
		return "", credit, fmt.Errorf("source_url %q is not an https address on %s", credit.SourceURL, strings.Join(photoPageHosts, " or "))
	case credit.License == "":
		return "", credit, errors.New("license is empty")
	case credit.LicenseURL != "" && !isURL(credit.LicenseURL, nil, "https", "http"):
		return "", credit, fmt.Errorf("license_url %q is not a web address", credit.LicenseURL)
	}

	return row["image_url"], credit, nil
}

// isURL reports whether raw is an address of one of the schemes and hosts, or of
// any host when there are none.
func isURL(raw string, hosts []string, schemes ...string) bool {
	parsed, err := url.Parse(raw)

	return err == nil && slices.Contains(schemes, parsed.Scheme) && parsed.Host != "" && parsed.User == nil &&
		(len(hosts) == 0 || slices.Contains(hosts, parsed.Host))
}
