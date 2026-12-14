package football

import "slices"

type (
	// TeamProfileMetric is one metric of a team's profile in an edition: the
	// value in the metric's unit (a per-match average when PerMatch, with the
	// season total beside it), the team's place among the Of teams FIFA has the
	// metric for, and the family it belongs to.
	TeamProfileMetric struct {
		Key      string  `json:"key"`
		Group    string  `json:"group"`
		Unit     string  `json:"unit"`
		PerMatch bool    `json:"per_match"`
		Value    float64 `json:"value"`
		Total    float64 `json:"total,omitempty"`
		Rank     uint    `json:"rank"`
		Of       uint    `json:"of"`
	}

	// TeamProfile is everything the fdh-api statistics say about a team in an
	// edition, in the display order of TeamStatMetrics. A metric the edition has
	// no data for is absent, never a zero.
	TeamProfile struct {
		Team          Team                `json:"team"`
		MatchesPlayed uint                `json:"matches_played"`
		Metrics       []TeamProfileMetric `json:"metrics"`
	}
)

// BuildTeamProfiles turns the raw season values of each profile metric, keyed
// by the metric's public key, into the profile of every team, ordered by team
// ID. Ranks come from TeamStatMetric.Rank, so a metric is left out for a team
// that has no value for it (FIFA sends zeros for a metric it does not track).
func BuildTeamProfiles(raw map[string][]TeamStatRankingEntry) []TeamProfile {
	byTeam := make(map[uint]*TeamProfile)
	order := make([]uint, 0)

	for _, m := range TeamStatMetrics() {
		if m.Group == "" {
			continue
		}

		ranked := m.Rank(raw[m.Key])
		for _, e := range ranked {
			p, ok := byTeam[e.Team.TeamID]
			if !ok {
				p = &TeamProfile{Team: e.Team, MatchesPlayed: e.MatchesPlayed, Metrics: []TeamProfileMetric{}}
				byTeam[e.Team.TeamID] = p
				order = append(order, e.Team.TeamID)
			}

			p.Metrics = append(p.Metrics, TeamProfileMetric{
				Key: m.Key, Group: m.Group, Unit: m.Unit, PerMatch: m.PerMatch,
				Value: e.Value, Total: e.Total, Rank: e.Rank, Of: uint(len(ranked)),
			})
		}
	}

	profiles := make([]TeamProfile, 0, len(order))
	for _, id := range order {
		profiles = append(profiles, *byTeam[id])
	}

	slices.SortFunc(profiles, func(a, b TeamProfile) int {
		return int(a.Team.TeamID) - int(b.Team.TeamID)
	})

	return profiles
}
