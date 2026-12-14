package fifa

import (
	"time"

	"almanaque/pkg/football"
)

type (
	// MatchKeyResponse is FIFA's hierarchical match key shared by calendar,
	// live match details, and match timeline payloads.
	MatchKeyResponse struct {
		IDCompetition string  `json:"IdCompetition"`
		IDSeason      string  `json:"IdSeason"`
		IDStage       string  `json:"IdStage"`
		IDGroup       *string `json:"IdGroup"`
		IDMatch       string  `json:"IdMatch"`
	}

	// BallPossessionResponse is the possession block of a match: the whole-match
	// percentages (0-100). Intervals and LastX are not read.
	BallPossessionResponse struct {
		OverallHome float64 `json:"OverallHome"`
		OverallAway float64 `json:"OverallAway"`
	}

	// MatchResponse is FIFA's match payload.
	MatchResponse struct {
		MatchKeyResponse
		Attendance           string                  `json:"Attendance"`
		Date                 time.Time               `json:"Date"`
		LocalDate            time.Time               `json:"LocalDate"`
		Home                 *MatchTeamResponse      `json:"Home"`
		Away                 *MatchTeamResponse      `json:"Away"`
		HomeTeamScore        uint                    `json:"HomeTeamScore"`
		AwayTeamScore        uint                    `json:"AwayTeamScore"`
		HomeTeamPenaltyScore *uint                   `json:"HomeTeamPenaltyScore"`
		AwayTeamPenaltyScore *uint                   `json:"AwayTeamPenaltyScore"`
		Stadium              StadiumResponse         `json:"Stadium"`
		MatchTime            *string                 `json:"MatchTime"`
		Winner               *string                 `json:"Winner"`
		PlaceHolderA         *string                 `json:"PlaceHolderA"`
		PlaceHolderB         *string                 `json:"PlaceHolderB"`
		MatchStatus          uint                    `json:"MatchStatus"`
		ResultType           uint                    `json:"ResultType"`
		MatchNumber          uint                    `json:"MatchNumber"`
		Properties           MatchProperties         `json:"Properties"`
		BallPossession       *BallPossessionResponse `json:"BallPossession"`
	}

	// MatchProperties is the free-form bag FIFA attaches to a match. Only the
	// IdIFES is read: the match's key in the fdh-api.
	MatchProperties struct {
		IDIFES string `json:"IdIFES"`
	}

	// MatchTeamResponse is FIFA's match team payload, shared by calendar
	// matches and live team sheets.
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
		MatchKey:   mr.toMatchKey(),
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
		IFESID:          stringToUint(mr.Properties.IDIFES),
	}

	// null for every 2026 match so far, which stays nil (0 would be a real value).
	if mr.BallPossession != nil {
		m.HomePossession = &mr.BallPossession.OverallHome
		m.AwayPossession = &mr.BallPossession.OverallAway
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

// ToDomain maps the response to its domain entity. FIFA sends null for a side
// not decided yet (a knockout slot, a playoff berth), which maps to the zero
// MatchTeam, so it is safe on a nil receiver.
func (mtr *MatchTeamResponse) ToDomain() football.MatchTeam {
	if mtr == nil {
		return football.MatchTeam{}
	}

	return football.MatchTeam{
		TeamID:  stringToUint(mtr.IDTeam),
		Tactics: mtr.Tactics,
	}
}

func (mk MatchKeyResponse) toMatchKey() football.MatchKey {
	return football.MatchKey{
		MatchID:       stringToUint(mk.IDMatch),
		CompetitionID: stringToUint(mk.IDCompetition),
		SeasonID:      stringToUint(mk.IDSeason),
		StageID:       stringToUint(mk.IDStage),
		GroupID:       stringPtrToUintPtr(mk.IDGroup),
	}
}
