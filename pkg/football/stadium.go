package football

type (
	// Stadium is a venue a match is played at. FIFA carries much more than
	// this — capacity, turf, roof, coordinates, postal address — but only the
	// fields below are mapped; see internal/fifa/testdata/stadiums.json for
	// what else is on the wire.
	Stadium struct {
		StadiumID uint `json:"stadium_id"`
		// Name is the stadium's localized name. FIFA drops sponsor names for
		// its own competitions, so Atlanta's venue is "Atlanta Stadium".
		Name string `json:"name"`
		// CityID resolves through GetCity to the City the stadium sits in.
		CityID uint `json:"city_id"`
	}
)
