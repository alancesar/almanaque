package football

type (
	// Confederation is one of FIFA's six continental bodies — AFC, CAF,
	// CONCACAF, CONMEBOL, OFC and UEFA. Member associations sit under a
	// confederation, and teams reference it through Team.ConfederationCode.
	Confederation struct {
		// ConfederationCode is FIFA's code, e.g. "CONMEBOL". It is the
		// acronym in upper case.
		ConfederationCode string `json:"confederation_code"`
		// Name is the confederation's official name, which FIFA gives in its
		// own working language rather than English — CONMEBOL comes back as
		// "Confederación Sudamericana de Fútbol".
		Name string `json:"name"`
		// Acronym is the same code as ConfederationCode but in FIFA's
		// preferred casing, e.g. "Concacaf" for "CONCACAF".
		Acronym string `json:"acronym"`
		// CountryCode is the country the confederation is headquartered in,
		// e.g. "SUI" for UEFA — not a country it governs.
		CountryCode string `json:"country_code"`
	}
)
