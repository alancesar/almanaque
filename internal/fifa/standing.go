package fifa

import "fifa-dataset/pkg/football"

type (
	// StandingResponse is FIFA's standing payload: one team's line in a stage's
	// table.
	StandingResponse struct {
		IDCompetition       string  `json:"IdCompetition"`
		IDSeason            string  `json:"IdSeason"`
		IDStage             string  `json:"IdStage"`
		IDGroup             *string `json:"IdGroup"`
		IDTeam              string  `json:"IdTeam"`
		Position            uint    `json:"Position"`
		Played              uint    `json:"Played"`
		Won                 uint    `json:"Won"`
		Drawn               uint    `json:"Drawn"`
		Lost                uint    `json:"Lost"`
		For                 uint    `json:"For"`
		Against             uint    `json:"Against"`
		GoalsDiference      int     `json:"GoalsDiference"`
		Points              uint    `json:"Points"`
		QualificationStatus string  `json:"QualificationStatus"`
		FairPlayCoefficient float64 `json:"FairPlayCoefficient"`
		TeamConductScore    int     `json:"TeamConductScore"`
	}

	// StandingsResponse is a list of standing lines.
	StandingsResponse []StandingResponse
)

// ToDomain maps the response to its domain entity.
func (sr StandingResponse) ToDomain() football.Standing {
	return football.Standing{
		SeasonID:            stringToUint(sr.IDSeason),
		CompetitionID:       stringToUint(sr.IDCompetition),
		StageID:             stringToUint(sr.IDStage),
		GroupID:             stringPtrToUintPtr(sr.IDGroup),
		TeamID:              stringToUint(sr.IDTeam),
		Position:            sr.Position,
		Played:              sr.Played,
		Won:                 sr.Won,
		Drawn:               sr.Drawn,
		Lost:                sr.Lost,
		GoalsFor:            sr.For,
		GoalsAgainst:        sr.Against,
		GoalDifference:      sr.GoalsDiference,
		Points:              sr.Points,
		QualificationStatus: sr.QualificationStatus,
		FairPlayCoefficient: sr.FairPlayCoefficient,
		TeamConductScore:    sr.TeamConductScore,
	}
}

// ToDomain maps the responses to their domain entities.
func (sr StandingsResponse) ToDomain() []football.Standing {
	standings := make([]football.Standing, len(sr))
	for i, s := range sr {
		standings[i] = s.ToDomain()
	}

	return standings
}
