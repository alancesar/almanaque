package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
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
		CreatedAt         time.Time `db:"created_at"`
		UpdatedAt         time.Time `db:"updated_at"`
	}
)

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
	}
}

func (t Team) TableName() string {
	return "team"
}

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
	}
}
