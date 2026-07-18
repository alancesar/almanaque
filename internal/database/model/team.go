package model

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	Team struct {
		TeamID            uint `gorm:"primarykey"`
		CountryCode       string
		Country           Country `gorm:"foreignKey:CountryCode;references:CountryCode"`
		AssociationCode   string
		ConfederationCode string
		Confederation     Confederation `gorm:"foreignKey:ConfederationCode;references:ConfederationCode"`
		Name              string
		DisplayName       string
		ShortName         string
		Gender            uint
		Type              uint
		CreatedAt         time.Time
		UpdatedAt         time.Time
	}
)

func NewTeam(t football.Team) Team {
	return Team{
		TeamID:            t.TeamID,
		CountryCode:       t.CountryCode,
		Country:           Country{CountryCode: t.CountryCode},
		AssociationCode:   t.AssociationCode,
		ConfederationCode: t.ConfederationCode,
		Confederation:     Confederation{ConfederationCode: t.ConfederationCode},
		Name:              t.Name,
		DisplayName:       t.DisplayName,
		ShortName:         t.ShortName,
		Gender:            uint(t.Gender),
		Type:              uint(t.Type),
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
		Gender:            football.Gender(t.Gender),
		Type:              football.TeamType(t.Type),
	}
}
