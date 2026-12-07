package fifa

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// MatchResponse is FIFA's match payload.
	MatchResponse struct {
		IDCompetition        string            `json:"IdCompetition"`
		IDSeason             string            `json:"IdSeason"`
		IDStage              string            `json:"IdStage"`
		IDGroup              *string           `json:"IdGroup"`
		Attendance           string            `json:"Attendance"`
		IDMatch              string            `json:"IdMatch"`
		Date                 time.Time         `json:"Date"`
		LocalDate            time.Time         `json:"LocalDate"`
		Home                 MatchTeamResponse `json:"Home"`
		Away                 MatchTeamResponse `json:"Away"`
		HomeTeamScore        uint              `json:"HomeTeamScore"`
		AwayTeamScore        uint              `json:"AwayTeamScore"`
		HomeTeamPenaltyScore *uint             `json:"HomeTeamPenaltyScore"`
		AwayTeamPenaltyScore *uint             `json:"AwayTeamPenaltyScore"`
		Stadium              StadiumResponse   `json:"Stadium"`
		MatchTime            *string           `json:"MatchTime"`
		Winner               *string           `json:"Winner"`
		PlaceHolderA         *string           `json:"PlaceHolderA"`
		PlaceHolderB         *string           `json:"PlaceHolderB"`
		MatchStatus          uint              `json:"MatchStatus"`
		ResultType           uint              `json:"ResultType"`
		MatchNumber          uint              `json:"MatchNumber"`
	}

	// MatchesResponse is a list of MatchResponse.
	MatchesResponse []MatchResponse

	// MatchTeamResponse is FIFA's match team payload.
	MatchTeamResponse struct {
		Score        uint            `json:"Score"`
		IDTeam       string          `json:"IdTeam"`
		IDCountry    string          `json:"IdCountry"`
		PictureURL   string          `json:"PictureUrl"`
		TeamType     uint            `json:"TeamType"`
		AgeType      uint            `json:"AgeType"`
		Tactics      *string         `json:"Tactics"`
		TeamName     LocalizedString `json:"TeamName"`
		Abbreviation string          `json:"Abbreviation"`
	}
)

// ToDomain maps the response to its domain entity.
func (mr MatchResponse) ToDomain() football.Match {
	m := football.Match{
		MatchKey: football.MatchKey{
			MatchID:       stringToUint(mr.IDMatch),
			CompetitionID: stringToUint(mr.IDCompetition),
			SeasonID:      stringToUint(mr.IDSeason),
			StageID:       stringToUint(mr.IDStage),
			GroupID:       stringPtrToUintPtr(mr.IDGroup),
		},
		Attendance: stringToUint(mr.Attendance),
		Date:       mr.Date,
		LocalDate:  mr.LocalDate,
		HomeTeam:   mr.Home.ToDomain(),
		AwayTeam:   mr.Away.ToDomain(),
		RegularScore: football.Score{
			Home: mr.HomeTeamScore,
			Away: mr.AwayTeamScore,
		},
		Stadium:         mr.Stadium.ToDomain(),
		MatchTime:       mr.MatchTime,
		WinnerID:        stringPtrToUintPtr(mr.Winner),
		PlaceHolderHome: mr.PlaceHolderA,
		PlaceHolderAway: mr.PlaceHolderB,
		MatchStatus:     football.MatchStatus(mr.MatchStatus),
		ResultType:      football.ResultType(mr.ResultType),
		MatchNumber:     mr.MatchNumber,
	}

	// The 2022 calendar sends 0/0 instead of null for matches that never
	// reached a shootout, so only the result type tells the two apart.
	if football.ResultType(mr.ResultType) == football.ResultTypePenaltyShootout &&
		mr.HomeTeamPenaltyScore != nil && mr.AwayTeamPenaltyScore != nil {
		m.PenaltyShootoutScore = &football.Score{
			Home: *mr.HomeTeamPenaltyScore,
			Away: *mr.AwayTeamPenaltyScore,
		}
	}

	return m
}

// ToDomain maps the response to its domain entity.
func (mr MatchesResponse) ToDomain() []football.Match {
	matches := make([]football.Match, len(mr))
	for i, m := range mr {
		matches[i] = m.ToDomain()
	}

	return matches
}

// ToDomain maps the response to its domain entity.
func (mtr MatchTeamResponse) ToDomain() football.MatchTeam {
	return football.MatchTeam{
		TeamID:  stringToUint(mtr.IDTeam),
		Tactics: mtr.Tactics,
	}
}
