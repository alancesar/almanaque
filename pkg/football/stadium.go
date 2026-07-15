package football

type (
	Turf uint

	Stadium struct {
		StadiumID uint   `json:"stadium_id"`
		Name      string `json:"name"`
		CityID    uint   `json:"city_id"`
	}
)
