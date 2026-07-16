package football

type (
	Stadium struct {
		StadiumID uint   `json:"stadium_id"`
		Name      string `json:"name"`
		CityID    uint   `json:"city_id"`
	}
)
