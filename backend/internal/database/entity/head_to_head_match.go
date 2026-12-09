package entity

import "fifa-dataset/pkg/football"

type (
	// HeadToHeadMatch is the query result ListHeadToHeadMatches scans: a match
	// row joined with its competition, season, stage, stadium and team names.
	// It is a query result, not a table of its own.
	HeadToHeadMatch struct {
		Match
		CompetitionName string `db:"competition_name"`
		SeasonName      string `db:"season_name"`
		StageName       string `db:"stage_name"`
		StadiumName     string `db:"stadium_name"`
		HomeTeamName    string `db:"home_team_name"`
		AwayTeamName    string `db:"away_team_name"`
	}
)

// ToDomain maps the row to its domain entity.
func (h HeadToHeadMatch) ToDomain() football.HeadToHeadMatch {
	m := h.Match.ToDomain()
	m.Stadium.Name = h.StadiumName

	return football.HeadToHeadMatch{
		Match:           m,
		CompetitionName: h.CompetitionName,
		SeasonName:      h.SeasonName,
		StageName:       h.StageName,
		HomeTeamName:    h.HomeTeamName,
		AwayTeamName:    h.AwayTeamName,
	}
}
