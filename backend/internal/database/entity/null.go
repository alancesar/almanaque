package entity

import (
	"database/sql"
	"math"
	"time"

	"almanaque/pkg/football"
)

func nullUintPtr(v *uint) sql.NullInt64 {
	if v == nil {
		return sql.NullInt64{}
	}

	return sql.NullInt64{Int64: toInt64(*v), Valid: true}
}

func nullIntPtr(v *int) sql.NullInt64 {
	if v == nil {
		return sql.NullInt64{}
	}

	return sql.NullInt64{Int64: int64(*v), Valid: true}
}

func uintPtr(v sql.NullInt64) *uint {
	if !v.Valid {
		return nil
	}

	u := toUint(v.Int64)

	return &u
}

func intPtr(v sql.NullInt64) *int {
	if !v.Valid {
		return nil
	}

	i := int(v.Int64)

	return &i
}

func nullUint(v uint) sql.NullInt64 {
	if v == 0 {
		return sql.NullInt64{}
	}

	return sql.NullInt64{Int64: toInt64(v), Valid: true}
}

func uintVal(v sql.NullInt64) uint {
	if !v.Valid {
		return 0
	}

	return toUint(v.Int64)
}

func nullFloatPtr(v *float64) sql.NullFloat64 {
	if v == nil {
		return sql.NullFloat64{}
	}

	return sql.NullFloat64{Float64: *v, Valid: true}
}

func floatPtr(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}

	f := v.Float64

	return &f
}

// nullString maps an empty string to NULL.
func nullString(v string) sql.NullString {
	return sql.NullString{String: v, Valid: v != ""}
}

func nullStringPtr(v *string) sql.NullString {
	if v == nil {
		return sql.NullString{}
	}

	return sql.NullString{String: *v, Valid: true}
}

func stringPtr(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}

	s := v.String

	return &s
}

func nullTime(t time.Time) sql.NullTime {
	return sql.NullTime{Time: t, Valid: !t.IsZero()}
}

func locationOf(lat, lon sql.NullFloat64) *football.Location {
	if !lat.Valid || !lon.Valid {
		return nil
	}

	return &football.Location{
		Latitude:  lat.Float64,
		Longitude: lon.Float64,
	}
}

func toInt64(v uint) int64 {
	if v > math.MaxInt64 {
		return math.MaxInt64
	}

	return int64(v)
}

func toUint(v int64) uint {
	if v < 0 {
		return 0
	}

	return uint(v)
}
