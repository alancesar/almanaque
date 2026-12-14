package entity

import (
	"database/sql"

	"almanaque/pkg/football"
)

type (
	// MatchOfficial is the database row of the match official table.
	MatchOfficial struct {
		MatchID       uint          `db:"match_id"`
		CompetitionID uint          `db:"competition_id"`
		SeasonID      uint          `db:"season_id"`
		StageID       uint          `db:"stage_id"`
		GroupID       sql.NullInt64 `db:"group_id"`
		OfficialID    uint          `db:"official_id"`
		OfficialType  string        `db:"official_type"`
		Name          string        `db:"name"`
		ShortName     string        `db:"short_name"`
		CountryCode   string        `db:"country_code"`
	}
)

// NewMatchOfficial maps the domain match official to its database row.
func NewMatchOfficial(mk football.MatchKey, o football.MatchOfficial) MatchOfficial {
	return MatchOfficial{
		MatchID:       mk.MatchID,
		CompetitionID: mk.CompetitionID,
		SeasonID:      mk.SeasonID,
		StageID:       mk.StageID,
		GroupID:       nullUintPtr(mk.GroupID),
		OfficialID:    o.OfficialID,
		OfficialType:  o.Type.String(),
		Name:          o.Name,
		ShortName:     o.ShortName,
		CountryCode:   o.CountryCode,
	}
}

// ToDomain maps the database row back to its domain entity.
func (mo MatchOfficial) ToDomain() football.MatchOfficial {
	return football.MatchOfficial{
		OfficialID:  mo.OfficialID,
		Type:        football.ParseOfficialType(mo.OfficialType),
		Name:        mo.Name,
		ShortName:   mo.ShortName,
		CountryCode: mo.CountryCode,
	}
}
