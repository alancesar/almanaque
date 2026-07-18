package fifa

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	MatchResponse struct {
		IdCompetition        string            `json:"IdCompetition"`
		IdSeason             string            `json:"IdSeason"`
		IdStage              string            `json:"IdStage"`
		IdGroup              string            `json:"IdGroup"`
		Attendance           string            `json:"Attendance"`
		IdMatch              string            `json:"IdMatch"`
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

	MatchesResponse []MatchResponse

	MatchTeamResponse struct {
		Score        uint            `json:"Score"`
		IdTeam       string          `json:"IdTeam"`
		IdCountry    string          `json:"IdCountry"`
		PictureUrl   string          `json:"PictureUrl"`
		TeamType     uint            `json:"TeamType"`
		AgeType      uint            `json:"AgeType"`
		Tactics      *string         `json:"Tactics"`
		TeamName     LocalizedString `json:"TeamName"`
		Abbreviation string          `json:"Abbreviation"`
	}
)

func (mr MatchResponse) ToDomain() football.Match {
	m := football.Match{
		MatchKey: football.MatchKey{
			MatchID:       stringToUint(mr.IdMatch),
			CompetitionID: stringToUint(mr.IdCompetition),
			SeasonID:      stringToUint(mr.IdSeason),
			StageID:       stringToUint(mr.IdStage),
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

	if mr.IdGroup != "" {
		m.GroupID = new(stringToUint(mr.IdGroup))
	}

	if mr.HomeTeamPenaltyScore != nil && mr.AwayTeamPenaltyScore != nil {
		m.PenaltyShootoutScore = &football.Score{
			Home: *mr.HomeTeamPenaltyScore,
			Away: *mr.AwayTeamPenaltyScore,
		}
	}

	return m
}

func (mr MatchesResponse) ToDomain() []football.Match {
	matches := make([]football.Match, len(mr))
	for i, m := range mr {
		matches[i] = m.ToDomain()
	}

	return matches
}

func (mtr MatchTeamResponse) ToDomain() football.MatchTeam {
	return football.MatchTeam{
		Team: football.Team{
			TeamID: stringToUint(mtr.IdTeam),
		},
		Tactics: mtr.Tactics,
	}
}
