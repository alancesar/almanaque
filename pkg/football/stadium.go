package football

import (
	"time"
)

const (
	Artificial Turf = 0
	Grass      Turf = 1
)

type (
	Turf uint

	Stadium struct {
		StadiumID   uint      `json:"stadium_id"`
		Name        string    `json:"name"`
		CityID      uint      `json:"city_id"`
		CityName    string    `json:"city_name"`
		CountryCode string    `json:"country_code"`
		Capacity    uint      `json:"capacity"`
		Roof        bool      `json:"roof"`
		Turf        *Turf     `json:"turf"`
		Built       time.Time `json:"built"`
		Location    *Location `json:"location"`
	}
)

func (t Turf) String() string {
	switch t {
	case Artificial:
		return "Artificial"
	case Grass:
		return "Grass"
	default:
		return "Unknown"
	}
}
