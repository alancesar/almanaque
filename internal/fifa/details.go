package fifa

import (
	"time"
)

type (
	MatchDetailsResponse struct {
		IdMatch              string                   `json:"IdMatch"`
		IdStage              string                   `json:"IdStage"`
		IdGroup              *string                  `json:"IdGroup"`
		IdSeason             string                   `json:"IdSeason"`
		IdCompetition        string                   `json:"IdCompetition"`
		CompetitionName      LocalizedString          `json:"CompetitionName"`
		SeasonName           LocalizedString          `json:"SeasonName"`
		StageName            LocalizedString          `json:"StageName"`
		GroupName            LocalizedString          `json:"GroupName"`
		ResultType           uint                     `json:"ResultType"`
		MatchDay             string                   `json:"MatchDay"`
		MatchNumber          uint                     `json:"MatchNumber"`
		MatchStatus          uint                     `json:"MatchStatus"`
		OfficialityStatus    *uint                    `json:"OfficialityStatus"`
		HomeTeamPenaltyScore uint                     `json:"HomeTeamPenaltyScore"`
		AwayTeamPenaltyScore uint                     `json:"AwayTeamPenaltyScore"`
		Attendance           string                   `json:"Attendance"`
		Date                 time.Time                `json:"Date"`
		LocalDate            time.Time                `json:"LocalDate"`
		MatchTime            string                   `json:"MatchTime"`
		TimeDefined          *bool                    `json:"TimeDefined"`
		Winner               *string                  `json:"Winner"`
		Period               uint                     `json:"Period"`
		HomeTeam             MatchTeamDetailsResponse `json:"HomeTeam"`
		AwayTeam             MatchTeamDetailsResponse `json:"AwayTeam"`
		Officials            []OfficialResponse       `json:"Officials"`
	}

	MatchTeamDetailsResponse struct {
		Score          uint                   `json:"Score"`
		IdTeam         string                 `json:"IdTeam"`
		IdCountry      string                 `json:"IdCountry"`
		PictureUrl     string                 `json:"PictureUrl"`
		TeamType       uint                   `json:"TeamType"`
		AgeType        uint                   `json:"AgeType"`
		Tactics        string                 `json:"Tactics"`
		TeamName       LocalizedString        `json:"TeamName"`
		Abbreviation   string                 `json:"Abbreviation"`
		Coaches        []CoachResponse        `json:"Coaches"`
		Players        []PlayerDetailResponse `json:"Players"`
		Staffs         []StaffResponse        `json:"Staffs"`
		Goals          []GoalResponse         `json:"Goals"`
		Bookings       []BookingResponse      `json:"Bookings"`
		Substitutions  []SubstitutionResponse `json:"Substitutions"`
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
		SpecialStatus *uint           `json:"SpecialStatus"`
		Captain       bool            `json:"Captain"`
		PlayerName    LocalizedString `json:"PlayerName"`
		ShortName     LocalizedString `json:"ShortName"`
		Position      uint            `json:"Position"`
		FieldStatus   uint            `json:"FieldStatus"`
	}

	StaffResponse struct {
		IdStaff    string          `json:"IdStaff"`
		IdCountry  string          `json:"IdCountry"`
		Role       uint            `json:"Role"`
		PictureUrl *string         `json:"PictureUrl"`
		Name       LocalizedString `json:"Name"`
		Alias      LocalizedString `json:"Alias"`
	}

	GoalResponse struct {
		Type            uint   `json:"Type"`
		IdPlayer        string `json:"IdPlayer"`
		Minute          string `json:"Minute"`
		IdAssistPlayer  *string `json:"IdAssistPlayer"`
		Period          uint   `json:"Period"`
		IdTeam          string `json:"IdTeam"`
	}

	BookingResponse struct {
		Card        uint    `json:"Card"`
		Period      uint    `json:"Period"`
		IdPlayer    *string `json:"IdPlayer"`
		IdCoach     *string `json:"IdCoach"`
		IdStaff     *string `json:"IdStaff"`
		IdTeam      string  `json:"IdTeam"`
		Minute      string  `json:"Minute"`
	}

	SubstitutionResponse struct {
		Period               uint            `json:"Period"`
		Reason               uint            `json:"Reason"`
		SubstitutePosition   uint            `json:"SubstitutePosition"`
		IdPlayerOff          string          `json:"IdPlayerOff"`
		IdPlayerOn           string          `json:"IdPlayerOn"`
		PlayerOffName        LocalizedString `json:"PlayerOffName"`
		PlayerOnName         LocalizedString `json:"PlayerOnName"`
		Minute               string          `json:"Minute"`
		IdTeam               string          `json:"IdTeam"`
	}
)
