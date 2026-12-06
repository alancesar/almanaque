package fifa

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// SeasonStatsResponse is FIFA's season stats payload.
	SeasonStatsResponse struct {
		AverageAttendance    uint            `json:"AverageAttendance"`
		AverageTotalAttempts float64         `json:"AverageTotalAttempts"`
		EndDate              time.Time       `json:"EndDate"`
		GoalsPerMatch        float64         `json:"GoalsPerMatch"`
		GoalsScored          uint            `json:"GoalsScored"`
		IDSeason             string          `json:"IdSeason"`
		MatchesPlayed        uint            `json:"MatchesPlayed"`
		Name                 LocalizedString `json:"Name"`
		PictureURL           string          `json:"PictureUrl"`
		QualifiedTeams       uint            `json:"QualifiedTeams"`
		RedCardsPerMatch     float64         `json:"RedCardsPerMatch"`
		StartDate            time.Time       `json:"StartDate"`
		YellowCardsPerMatch  float64         `json:"YellowCardsPerMatch"`
	}

	// CompetitionStatsResponse is FIFA's competition stats payload.
	CompetitionStatsResponse struct {
		IDCompetition string                `json:"IdCompetition"`
		SeasonStats   []SeasonStatsResponse `json:"SeasonStats"`
	}
)

// ToDomain maps the response to its domain entity.
func (s SeasonStatsResponse) ToDomain() football.SeasonStats {
	return football.SeasonStats{
		SeasonID:            stringToUint(s.IDSeason),
		Name:                s.Name.Value(),
		AvgAttendance:       s.AverageAttendance,
		AvgTotalAttempts:    s.AverageTotalAttempts,
		GoalsPerMatch:       s.GoalsPerMatch,
		GoalsScored:         s.GoalsScored,
		MatchesPlayed:       s.MatchesPlayed,
		QualifiedTeams:      s.QualifiedTeams,
		RedCardsPerMatch:    s.RedCardsPerMatch,
		YellowCardsPerMatch: s.YellowCardsPerMatch,
		StartDate:           s.StartDate,
		EndDate:             s.EndDate,
	}
}

// ToDomain maps the response to its domain entity.
func (c CompetitionStatsResponse) ToDomain() football.CompetitionStats {
	stats := make([]football.SeasonStats, len(c.SeasonStats))
	for i, stat := range c.SeasonStats {
		stats[i] = stat.ToDomain()
	}

	return football.CompetitionStats{
		CompetitionID: stringToUint(c.IDCompetition),
		SeasonStats:   stats,
	}
}
