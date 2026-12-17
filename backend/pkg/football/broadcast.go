package football

type (
	// Broadcast is one channel that shows a match in a country: where to watch
	// it. A match has one per channel and country.
	Broadcast struct {
		MatchID     uint   `json:"match_id"`
		CountryCode string `json:"country_code"`
		ChannelID   uint   `json:"channel_id"`
		Name        string `json:"name"`
		// LogoURL is the channel's logo; empty when FIFA has none.
		LogoURL string `json:"logo_url"`
		// URL is where the channel streams or lists the match; empty when FIFA
		// gives none.
		URL string `json:"url"`
	}
)
