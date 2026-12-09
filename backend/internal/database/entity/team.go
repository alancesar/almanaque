package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// Team is the database row of the team table.
	Team struct {
		TeamID            uint      `db:"team_id"`
		CountryCode       string    `db:"country_code"`
		AssociationCode   string    `db:"association_code"`
		ConfederationCode string    `db:"confederation_code"`
		Name              string    `db:"name"`
		DisplayName       string    `db:"display_name"`
		ShortName         string    `db:"short_name"`
		Gender            string    `db:"gender"`
		Type              string    `db:"type"`
		AgeType           string    `db:"age_type"`
		CreatedAt         time.Time `db:"created_at"`
		UpdatedAt         time.Time `db:"updated_at"`
	}
)

// NewTeam maps the domain team to its database row.
func NewTeam(t football.Team) Team {
	return Team{
		TeamID:            t.TeamID,
		CountryCode:       t.CountryCode,
		AssociationCode:   t.AssociationCode,
		ConfederationCode: t.ConfederationCode,
		Name:              t.Name,
		DisplayName:       t.DisplayName,
		ShortName:         t.ShortName,
		Gender:            t.Gender.String(),
		Type:              t.Type.String(),
		AgeType:           t.AgeType.String(),
	}
}

// ToDomain maps the database row back to its domain entity.
func (t Team) ToDomain() football.Team {
	return football.Team{
		TeamID:            t.TeamID,
		CountryCode:       t.CountryCode,
		AssociationCode:   t.AssociationCode,
		ConfederationCode: t.ConfederationCode,
		Name:              t.Name,
		DisplayName:       t.DisplayName,
		ShortName:         t.ShortName,
		Gender:            football.ParseGender(t.Gender),
		Type:              football.ParseTeamType(t.Type),
		AgeType:           football.ParseAgeType(t.AgeType),
	}
}
