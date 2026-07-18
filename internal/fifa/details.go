package fifa

import (
	"fifa-dataset/pkg/football"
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
		Stadium              StadiumResponse          `json:"Stadium"`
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
		MatchTime            *string                  `json:"MatchTime"`
		TimeDefined          *bool                    `json:"TimeDefined"`
		Winner               *string                  `json:"Winner"`
		Period               uint                     `json:"Period"`
		HomeTeam             MatchTeamDetailsResponse `json:"HomeTeam"`
		AwayTeam             MatchTeamDetailsResponse `json:"AwayTeam"`
		Officials            []OfficialResponse       `json:"Officials"`
	}

	MatchTeamDetailsResponse struct {
		Score         uint                  `json:"Score"`
		IdTeam        string                `json:"IdTeam"`
		IdCountry     string                `json:"IdCountry"`
		PictureUrl    string                `json:"PictureUrl"`
		TeamType      uint                  `json:"TeamType"`
		AgeType       uint                  `json:"AgeType"`
		Tactics       *string               `json:"Tactics"`
		TeamName      LocalizedString       `json:"TeamName"`
		Abbreviation  string                `json:"Abbreviation"`
		Coaches       CoachesResponse       `json:"Coaches"`
		Players       PlayersDetailResponse `json:"Players"`
		Staffs        StaffsResponse        `json:"Staffs"`
		Goals         GoalsResponse         `json:"Goals"`
		Bookings      BookingsResponse      `json:"Bookings"`
		Substitutions SubstitutionsResponse `json:"Substitutions"`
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
		Type           uint    `json:"Type"`
		IdPlayer       string  `json:"IdPlayer"`
		Minute         string  `json:"Minute"`
		IdAssistPlayer *string `json:"IdAssistPlayer"`
		Period         uint    `json:"Period"`
		IdTeam         string  `json:"IdTeam"`
	}

	BookingResponse struct {
		Card     uint    `json:"Card"`
		Period   uint    `json:"Period"`
		IdPlayer *string `json:"IdPlayer"`
		IdCoach  *string `json:"IdCoach"`
		IdStaff  *string `json:"IdStaff"`
		IdTeam   string  `json:"IdTeam"`
		Minute   string  `json:"Minute"`
	}

	SubstitutionResponse struct {
		Period             uint            `json:"Period"`
		Reason             uint            `json:"Reason"`
		SubstitutePosition uint            `json:"SubstitutePosition"`
		IdPlayerOff        string          `json:"IdPlayerOff"`
		IdPlayerOn         string          `json:"IdPlayerOn"`
		PlayerOffName      LocalizedString `json:"PlayerOffName"`
		PlayerOnName       LocalizedString `json:"PlayerOnName"`
		Minute             string          `json:"Minute"`
		IdTeam             string          `json:"IdTeam"`
	}

	OfficialsResponse     []OfficialResponse
	CoachesResponse       []CoachResponse
	PlayersDetailResponse []PlayerDetailResponse
	StaffsResponse        []StaffResponse
	GoalsResponse         []GoalResponse
	BookingsResponse      []BookingResponse
	SubstitutionsResponse []SubstitutionResponse
)

func (d MatchDetailsResponse) ToDomain() football.MatchDetails {
	details := football.MatchDetails{
		MatchKey: football.MatchKey{
			MatchID:       stringToUint(d.IdMatch),
			CompetitionID: stringToUint(d.IdCompetition),
			SeasonID:      stringToUint(d.IdSeason),
			StageID:       stringToUint(d.IdStage),
			GroupID:       stringPtrToUintPtr(d.IdGroup),
		},
		Attendance: stringToUint(d.Attendance),
		Date:       d.Date,
		LocalDate:  d.LocalDate,
		HomeTeam:   d.HomeTeam.ToDomain(),
		AwayTeam:   d.AwayTeam.ToDomain(),
		RegularScore: football.Score{
			Home: d.HomeTeam.Score,
			Away: d.AwayTeam.Score,
		},
		Stadium:     d.Stadium.ToDomain(),
		MatchTime:   d.MatchTime,
		WinnerID:    stringPtrToUintPtr(d.Winner),
		MatchStatus: football.MatchStatus(d.MatchStatus),
		ResultType:  football.ResultType(d.ResultType),
		MatchNumber: d.MatchNumber,
	}

	if details.ResultType == football.ResultTypePenaltyShootout {
		details.PenaltyShootoutScore = &football.Score{
			Home: d.HomeTeamPenaltyScore,
			Away: d.AwayTeamPenaltyScore,
		}
	}

	return details
}

func (m MatchTeamDetailsResponse) ToDomain() football.MatchTeamDetails {
	return football.MatchTeamDetails{
		TeamID:        stringToUint(m.IdTeam),
		TeamName:      m.TeamName.Value(),
		Players:       m.Players.ToDomain(),
		Goals:         m.Goals.ToDomain(),
		Bookings:      m.Bookings.ToDomain(),
		Substitutions: m.Substitutions.ToDomain(),
		Staffs:        nil,
		Coaches:       nil,
	}
}

func (pdr PlayerDetailResponse) ToDomain() football.MatchPlayerDetails {
	return football.MatchPlayerDetails{
		Player: football.Player{
			PlayerID:  stringToUint(pdr.IdPlayer),
			Name:      pdr.PlayerName.Value(),
			ShortName: pdr.ShortName.Value(),
		},
		ShirtNumber: pdr.ShirtNumber,
		Status:      football.MatchPlayerStatus(pdr.Status),
		Captain:     pdr.Captain,
		Position:    football.PlayerPosition(pdr.Position),
		FieldStatus: football.PlayerFieldStatus(pdr.FieldStatus),
	}
}

func (pdr PlayersDetailResponse) ToDomain() []football.MatchPlayerDetails {
	players := make([]football.MatchPlayerDetails, len(pdr))
	for i, player := range pdr {
		players[i] = player.ToDomain()
	}

	return players
}

func (gr GoalResponse) ToDomain() football.MatchGoalDetails {
	return football.MatchGoalDetails{
		TeamID:         stringToUint(gr.IdTeam),
		PlayerID:       stringToUint(gr.IdPlayer),
		Type:           football.GoalType(gr.Type),
		AssistPlayerID: stringPtrToUintPtr(gr.IdAssistPlayer),
		Minute:         gr.Minute,
		Period:         football.MatchPeriod(gr.Period),
	}
}

func (gr GoalsResponse) ToDomain() []football.MatchGoalDetails {
	goals := make([]football.MatchGoalDetails, len(gr))
	for i, goal := range gr {
		goals[i] = goal.ToDomain()
	}

	return goals
}

func (br BookingResponse) ToDomain() football.MatchBookingDetails {
	return football.MatchBookingDetails{
		TeamID:   stringToUint(br.IdTeam),
		PlayerID: stringPtrToUintPtr(br.IdPlayer),
		CoachID:  stringPtrToUintPtr(br.IdCoach),
		StaffID:  stringPtrToUintPtr(br.IdStaff),
		Card:     football.CardType(br.Card),
		Minute:   br.Minute,
		Period:   football.MatchPeriod(br.Period),
	}
}

func (br BookingsResponse) ToDomain() []football.MatchBookingDetails {
	bookings := make([]football.MatchBookingDetails, len(br))
	for i, booking := range br {
		bookings[i] = booking.ToDomain()
	}

	return bookings
}

func (sr SubstitutionResponse) ToDomain() football.MatchSubstitutionDetails {
	return football.MatchSubstitutionDetails{
		TeamID:             stringToUint(sr.IdTeam),
		PlayerOffID:        stringToUint(sr.IdPlayerOff),
		PlayerOnID:         stringToUint(sr.IdPlayerOn),
		Minute:             sr.Minute,
		Period:             football.MatchPeriod(sr.Period),
		Reason:             football.SubstitutionReason(sr.Reason),
		SubstitutePosition: football.PlayerPosition(sr.SubstitutePosition),
	}
}

func (sr SubstitutionsResponse) ToDomain() []football.MatchSubstitutionDetails {
	substitutions := make([]football.MatchSubstitutionDetails, len(sr))
	for i, substitution := range sr {
		substitutions[i] = substitution.ToDomain()
	}

	return substitutions
}
