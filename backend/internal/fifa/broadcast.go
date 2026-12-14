package fifa

import (
	"strings"

	"almanaque/pkg/football"
)

type (
	// BroadcastsResponse is FIFA's listing of the channels that show a season's
	// matches in one country: a bare object, not the paged envelope, and a
	// bare null for a country or season it has nothing for.
	BroadcastsResponse struct {
		IDSeason  string                   `json:"IdSeason"`
		IDCountry string                   `json:"IdCountry"`
		Matches   []BroadcastMatchResponse `json:"Matches"`
	}

	// BroadcastMatchResponse is the channels of one match.
	BroadcastMatchResponse struct {
		IDMatch string                    `json:"IdMatch"`
		Sources []BroadcastSourceResponse `json:"Sources"`
	}

	// BroadcastSourceResponse is one channel that shows a match.
	BroadcastSourceResponse struct {
		IDChannel    string `json:"IdChannel"`
		Name         string `json:"Name"`
		Logo         string `json:"Logo"`
		URL          string `json:"Url"`
		TVChannelURL string `json:"TvChannelUrl"`
	}
)

// ToDomain maps the listing to one Broadcast per match and channel. FIFA pads
// the URLs with whitespace, and sometimes lists a channel twice for a match
// (one line per language): the first line wins.
func (br BroadcastsResponse) ToDomain() []football.Broadcast {
	var broadcasts []football.Broadcast

	for _, match := range br.Matches {
		seen := make(map[uint]bool, len(match.Sources))

		for _, source := range match.Sources {
			channelID := stringToUint(source.IDChannel)
			if channelID == 0 || seen[channelID] {
				continue
			}

			seen[channelID] = true

			url := strings.TrimSpace(source.URL)
			if url == "" {
				url = strings.TrimSpace(source.TVChannelURL)
			}

			broadcasts = append(broadcasts, football.Broadcast{
				MatchID:     stringToUint(match.IDMatch),
				CountryCode: br.IDCountry,
				ChannelID:   channelID,
				Name:        strings.TrimSpace(source.Name),
				LogoURL:     strings.TrimSpace(source.Logo),
				URL:         url,
			})
		}
	}

	return broadcasts
}
