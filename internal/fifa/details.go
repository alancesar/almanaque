package fifa

import (
	"time"
)

type (
	MatchDetailsResponse struct {
		IdMatch                   string                     `json:"IdMatch"`
		IdStage                   string                     `json:"IdStage"`
		IdGroup                   *string                    `json:"IdGroup"`
		IdSeason                  string                     `json:"IdSeason"`
		IdCompetition             string                     `json:"IdCompetition"`
		CoverageLevel             *string                    `json:"CoverageLevel"`
		CompetitionName           LocalizedString            `json:"CompetitionName"`
		SeasonName                LocalizedString            `json:"SeasonName"`
		SeasonShortName           LocalizedString            `json:"SeasonShortName"`
		StageName                 LocalizedString            `json:"StageName"`
		GroupName                 LocalizedString            `json:"GroupName"`
		Stadium                   StadiumResponse            `json:"Stadium"`
		ResultType                uint                       `json:"ResultType"`
		MatchDay                  string                     `json:"MatchDay"`
		MatchNumber               uint                       `json:"MatchNumber"`
		MatchStatus               uint                       `json:"MatchStatus"`
		OfficialityStatus         *uint                      `json:"OfficialityStatus"`
		HomeTeamPenaltyScore      uint                       `json:"HomeTeamPenaltyScore"`
		AwayTeamPenaltyScore      uint                       `json:"AwayTeamPenaltyScore"`
		AggregateHomeTeamScore    *uint                      `json:"AggregateHomeTeamScore"`
		AggregateAwayTeamScore    *uint                      `json:"AggregateAwayTeamScore"`
		Weather                   WeatherDetailsResponse     `json:"Weather"`
		Attendance                string                     `json:"Attendance"`
		Date                      time.Time                  `json:"Date"`
		LocalDate                 time.Time                  `json:"LocalDate"`
		MatchTime                 string                     `json:"MatchTime"`
		TimeDefined               *bool                      `json:"TimeDefined"`
		FirstHalfTime             *string                    `json:"FirstHalfTime"`
		SecondHalfTime            *string                    `json:"SecondHalfTime"`
		FirstHalfExtraTime        *string                    `json:"FirstHalfExtraTime"`
		SecondHalfExtraTime       *string                    `json:"SecondHalfExtraTime"`
		Winner                    *string                    `json:"Winner"`
		Period                    uint                       `json:"Period"`
		HomeTeam                  MatchTeamDetailsResponse   `json:"HomeTeam"`
		AwayTeam                  MatchTeamDetailsResponse   `json:"AwayTeam"`
		Officials                 []OfficialResponse         `json:"Officials"`
		BallPossession            BallPossessionResponse     `json:"BallPossession"`
		TerritorialPossesion      TerritorialPossession      `json:"TerritorialPossesion"`
		TerritorialThirdPossesion TerritorialThirdPossession `json:"TerritorialThirdPossesion"`
		Properties                PropertiesResponse         `json:"Properties"`
		IsUpdateable              *bool                      `json:"IsUpdateable"`
	}

	WeatherDetailsResponse struct {
		Humidity      string          `json:"Humidity"`
		Temperature   string          `json:"Temperature"`
		WindSpeed     string          `json:"WindSpeed"`
		Type          uint            `json:"Type"`
		TypeLocalized LocalizedString `json:"TypeLocalized"`
	}

	MatchTeamDetailsResponse struct {
		Score        uint                   `json:"Score"`
		Side         *string                `json:"Side"`
		IdTeam       string                 `json:"IdTeam"`
		IdCountry    string                 `json:"IdCountry"`
		PictureUrl   string                 `json:"PictureUrl"`
		TeamType     uint                   `json:"TeamType"`
		AgeType      uint                   `json:"AgeType"`
		Tactics      string                 `json:"Tactics"`
		TeamName     LocalizedString        `json:"TeamName"`
		Abbreviation string                 `json:"Abbreviation"`
		Coaches      []CoachResponse        `json:"Coaches"`
		Players      []PlayerDetailResponse `json:"Players"`
	}

	OfficialResponse struct {
		IdCountry     string          `json:"IdCountry"`
		OfficialId    string          `json:"OfficialId"`
		Name          LocalizedString `json:"Name"`
		NameShort     LocalizedString `json:"NameShort"`
		OfficialType  uint            `json:"OfficialType"`
		TypeLocalized LocalizedString `json:"TypeLocalized"`
	}

	CoachResponse struct {
		IdCoach       string          `json:"IdCoach"`
		IdCountry     string          `json:"IdCountry"`
		PictureUrl    *string         `json:"PictureUrl"`
		Name          LocalizedString `json:"Name"`
		Alias         LocalizedString `json:"Alias"`
		Role          uint            `json:"Role"`
		SpecialStatus *uint           `json:"SpecialStatus"`
	}

	PlayerDetailResponse struct {
		IdPlayer      string          `json:"IdPlayer"`
		IdTeam        string          `json:"IdTeam"`
		ShirtNumber   uint            `json:"ShirtNumber"`
		Status        uint            `json:"Status"`
		SpecialStatus uint            `json:"SpecialStatus"`
		Captain       bool            `json:"Captain"`
		PlayerName    LocalizedString `json:"PlayerName"`
		ShortName     LocalizedString `json:"ShortName"`
		Position      uint            `json:"Position"`
		PlayerPicture PictureResponse `json:"PlayerPicture"`
		FieldStatus   uint            `json:"FieldStatus"`
		LineupX       float64         `json:"LineupX"`
		LineupY       float64         `json:"LineupY"`
	}

	PictureResponse struct {
		Id         string `json:"Id"`
		PictureUrl string `json:"PictureUrl"`
	}

	BallPossessionResponse struct {
		HomeTeam uint `json:"HomeTeam"`
		AwayTeam uint `json:"AwayTeam"`
	}

	TerritorialPossession struct {
		HomeTeam uint `json:"HomeTeam"`
		AwayTeam uint `json:"AwayTeam"`
	}

	TerritorialThirdPossession struct {
		HomeDefensive uint `json:"HomeDefensive"`
		HomeMid       uint `json:"HomeMid"`
		HomeOffensive uint `json:"HomeOffensive"`
		AwayDefensive uint `json:"AwayDefensive"`
		AwayMid       uint `json:"AwayMid"`
		AwayOffensive uint `json:"AwayOffensive"`
	}

	PropertiesResponse struct {
		IdIFES *string `json:"IdIFES"`
	}
)
