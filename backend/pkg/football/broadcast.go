package football

import "time"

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

	// BroadcastCountry is a country whose broadcasts the ingestion stores.
	BroadcastCountry struct {
		// CountryCode is FIFA's three-letter code ("BRA").
		CountryCode string    `json:"country_code"`
		CreatedAt   time.Time `json:"created_at"`
		// Matches and Channels count the stored broadcasts of the country: the
		// matches with a listing and the listings.
		Matches  uint `json:"matches"`
		Channels uint `json:"channels"`
	}

	// BroadcastsResult is what a broadcasts refresh run did.
	BroadcastsResult struct {
		// Countries is how many configured countries were fetched; Failed, how
		// many of them FIFA could not answer.
		Countries uint `json:"countries"`
		Failed    uint `json:"failed"`
		// Matches and Channels count what was stored, across the countries.
		Matches  uint `json:"matches"`
		Channels uint `json:"channels"`
	}

	// SeasonBroadcasts is the admin's view of a season's broadcasts: what is
	// stored per configured country and the last refresh run.
	SeasonBroadcasts struct {
		SeasonID  uint               `json:"season_id"`
		Countries []BroadcastCountry `json:"countries"`
		// LastRun is nil when the season never had a refresh.
		LastRun *JobRun `json:"last_run"`
	}
)
