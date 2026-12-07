package fifa

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// MatchDetailsResponse is FIFA's match details payload.
	MatchDetailsResponse struct {
		IDMatch              string             `json:"IdMatch"`
		IDStage              string             `json:"IdStage"`
		IDGroup              *string            `json:"IdGroup"`
		IDSeason             string             `json:"IdSeason"`
		IDCompetition        string             `json:"IdCompetition"`
		CompetitionName      LocalizedString    `json:"CompetitionName"`
		SeasonName           LocalizedString    `json:"SeasonName"`
		StageName            LocalizedString    `json:"StageName"`
		GroupName            LocalizedString    `json:"GroupName"`
		Stadium              StadiumResponse    `json:"Stadium"`
		ResultType           uint               `json:"ResultType"`
		MatchDay             string             `json:"MatchDay"`
		MatchNumber          uint               `json:"MatchNumber"`
		MatchStatus          uint               `json:"MatchStatus"`
		OfficialityStatus    *uint              `json:"OfficialityStatus"`
		HomeTeamPenaltyScore uint               `json:"HomeTeamPenaltyScore"`
		AwayTeamPenaltyScore uint               `json:"AwayTeamPenaltyScore"`
		Attendance           string             `json:"Attendance"`
		Date                 time.Time          `json:"Date"`
		LocalDate            time.Time          `json:"LocalDate"`
		MatchTime            *string            `json:"MatchTime"`
		TimeDefined          *bool              `json:"TimeDefined"`
		Winner               *string            `json:"Winner"`
		Period               uint               `json:"Period"`
		HomeTeam             TeamSheetResponse  `json:"HomeTeam"`
		AwayTeam             TeamSheetResponse  `json:"AwayTeam"`
		Officials            []OfficialResponse `json:"Officials"`
	}

	// TeamSheetResponse is FIFA's team sheet payload.
	TeamSheetResponse struct {
		Score         uint                  `json:"Score"`
		IDTeam        string                `json:"IdTeam"`
		IDCountry     string                `json:"IdCountry"`
		PictureURL    string                `json:"PictureUrl"`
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

	// OfficialResponse is FIFA's official payload.
	OfficialResponse struct {
		IDCountry     string          `json:"IdCountry"`
		OfficialID    string          `json:"OfficialId"`
		Name          LocalizedString `json:"Name"`
		NameShort     LocalizedString `json:"NameShort"`
		OfficialType  uint            `json:"OfficialType"`
		TypeLocalized LocalizedString `json:"TypeLocalized"`
	}

	// CoachResponse is FIFA's coach payload.
	CoachResponse struct {
		IDCoach       string          `json:"IdCoach"`
		IDCountry     string          `json:"IdCountry"`
		PictureURL    *string         `json:"PictureUrl"`
		Name          LocalizedString `json:"Name"`
		Alias         LocalizedString `json:"Alias"`
		Role          uint            `json:"Role"`
		SpecialStatus *uint           `json:"SpecialStatus"`
	}

	// PlayerDetailResponse is FIFA's player detail payload.
	PlayerDetailResponse struct {
		IDPlayer      string          `json:"IdPlayer"`
		IDTeam        string          `json:"IdTeam"`
		ShirtNumber   uint            `json:"ShirtNumber"`
		Status        uint            `json:"Status"`
		SpecialStatus *uint           `json:"SpecialStatus"`
		Captain       bool            `json:"Captain"`
		PlayerName    LocalizedString `json:"PlayerName"`
		ShortName     LocalizedString `json:"ShortName"`
		Position      uint            `json:"Position"`
		FieldStatus   uint            `json:"FieldStatus"`
		LineupX       *float32        `json:"LineupX"`
		LineupY       *float32        `json:"LineupY"`
	}

	// StaffResponse is FIFA's staff payload.
	StaffResponse struct {
		IDStaff    string          `json:"IdStaff"`
		IDCountry  string          `json:"IdCountry"`
		Role       uint            `json:"Role"`
		PictureURL *string         `json:"PictureUrl"`
		Name       LocalizedString `json:"Name"`
		Alias      LocalizedString `json:"Alias"`
	}

	// GoalResponse is FIFA's goal payload.
	GoalResponse struct {
		Type           uint    `json:"Type"`
		IDPlayer       string  `json:"IdPlayer"`
		Minute         string  `json:"Minute"`
		IDAssistPlayer *string `json:"IdAssistPlayer"`
		Period         uint    `json:"Period"`
		IDTeam         string  `json:"IdTeam"`
	}

	// BookingResponse is FIFA's booking payload.
	BookingResponse struct {
		Card     uint    `json:"Card"`
		Period   uint    `json:"Period"`
		IDPlayer *string `json:"IdPlayer"`
		IDCoach  *string `json:"IdCoach"`
		IDStaff  *string `json:"IdStaff"`
		IDTeam   string  `json:"IdTeam"`
		Minute   string  `json:"Minute"`
	}

	// SubstitutionResponse is FIFA's substitution payload.
	SubstitutionResponse struct {
		Period             uint            `json:"Period"`
		Reason             uint            `json:"Reason"`
		SubstitutePosition uint            `json:"SubstitutePosition"`
		IDPlayerOff        string          `json:"IdPlayerOff"`
		IDPlayerOn         string          `json:"IdPlayerOn"`
		PlayerOffName      LocalizedString `json:"PlayerOffName"`
		PlayerOnName       LocalizedString `json:"PlayerOnName"`
		Minute             string          `json:"Minute"`
		IDTeam             string          `json:"IdTeam"`
	}

	// OfficialsResponse is a list of OfficialResponse.
	OfficialsResponse []OfficialResponse
	// CoachesResponse is a list of CoachResponse.
	CoachesResponse []CoachResponse
	// PlayersDetailResponse is a list of PlayerDetailResponse.
	PlayersDetailResponse []PlayerDetailResponse
	// StaffsResponse is a list of StaffResponse.
	StaffsResponse []StaffResponse
	// GoalsResponse is a list of GoalResponse.
	GoalsResponse []GoalResponse
	// BookingsResponse is a list of BookingResponse.
	BookingsResponse []BookingResponse
	// SubstitutionsResponse is a list of SubstitutionResponse.
	SubstitutionsResponse []SubstitutionResponse
)

// ToDomain maps the response to its domain entity.
func (d MatchDetailsResponse) ToDomain() football.MatchDetails {
	return football.MatchDetails{
		MatchKey: football.MatchKey{
			MatchID:       stringToUint(d.IDMatch),
			CompetitionID: stringToUint(d.IDCompetition),
			SeasonID:      stringToUint(d.IDSeason),
			StageID:       stringToUint(d.IDStage),
			GroupID:       stringPtrToUintPtr(d.IDGroup),
		},
		HomeTeam: d.HomeTeam.ToDomain(),
		AwayTeam: d.AwayTeam.ToDomain(),
	}
}

// ToDomain maps the response to its domain entity.
func (m TeamSheetResponse) ToDomain() football.TeamSheet {
	return football.TeamSheet{
		TeamID:        stringToUint(m.IDTeam),
		Coaches:       m.Coaches.ToDomain(),
		Players:       m.Players.ToDomain(),
		Staffs:        m.Staffs.ToDomain(),
		Goals:         m.Goals.ToDomain(),
		Bookings:      m.Bookings.ToDomain(),
		Substitutions: m.Substitutions.ToDomain(),
	}
}

// ToDomain maps the response to its domain entity.
func (cr CoachResponse) ToDomain() football.MatchCoachDetails {
	return football.MatchCoachDetails{
		CoachID:     cr.IDCoach,
		CountryCode: cr.IDCountry,
		Name:        cr.Name.Value(),
		Alias:       cr.Alias.Value(),
		Role:        cr.Role,
	}
}

// ToDomain maps the response to its domain entity.
func (cr CoachesResponse) ToDomain() []football.MatchCoachDetails {
	coaches := make([]football.MatchCoachDetails, len(cr))
	for i, coach := range cr {
		coaches[i] = coach.ToDomain()
	}

	return coaches
}

// ToDomain maps the response to its domain entity.
func (sr StaffResponse) ToDomain() football.MatchStaffDetails {
	return football.MatchStaffDetails{
		StaffID:     sr.IDStaff,
		CountryCode: sr.IDCountry,
		Role:        sr.Role,
		Name:        sr.Name.Value(),
		Alias:       sr.Alias.Value(),
	}
}

// ToDomain maps the response to its domain entity.
func (sr StaffsResponse) ToDomain() []football.MatchStaffDetails {
	staffs := make([]football.MatchStaffDetails, len(sr))
	for i, staff := range sr {
		staffs[i] = staff.ToDomain()
	}

	return staffs
}

// ToDomain maps the response to its domain entity.
func (pdr PlayerDetailResponse) ToDomain(order uint) football.MatchPlayerDetails {
	var lineupX, lineupY float32
	if pdr.LineupX != nil {
		lineupX = *pdr.LineupX
	}

	if pdr.LineupY != nil {
		lineupY = *pdr.LineupY
	}

	return football.MatchPlayerDetails{
		LineupX:     lineupX,
		LineupY:     lineupY,
		Order:       order,
		PlayerID:    stringToUint(pdr.IDPlayer),
		ShirtNumber: pdr.ShirtNumber,
		Status:      football.MatchPlayerStatus(pdr.Status),
		Captain:     pdr.Captain,
		Position:    football.PlayerPosition(pdr.Position),
		FieldStatus: football.PlayerFieldStatus(pdr.FieldStatus),
	}
}

// ToDomain maps the response to its domain entity.
func (pdr PlayersDetailResponse) ToDomain() []football.MatchPlayerDetails {
	players := make([]football.MatchPlayerDetails, len(pdr))
	for i, player := range pdr {
		players[i] = player.ToDomain(uint(i))
	}

	return players
}

// ToDomain maps the response to its domain entity.
func (gr GoalResponse) ToDomain(order uint) football.MatchGoalDetails {
	return football.MatchGoalDetails{
		TeamID:               stringToUint(gr.IDTeam),
		PlayerID:             stringToUint(gr.IDPlayer),
		Order:                order,
		Type:                 football.GoalType(gr.Type),
		ConcededGoalkeeperID: stringPtrToUintPtr(gr.IDAssistPlayer),
		Minute:               gr.Minute,
		Period:               football.MatchPeriod(gr.Period),
	}
}

// ToDomain maps the response to its domain entity.
func (gr GoalsResponse) ToDomain() []football.MatchGoalDetails {
	goals := make([]football.MatchGoalDetails, len(gr))
	for i, goal := range gr {
		goals[i] = goal.ToDomain(uint(i))
	}

	return goals
}

// ToDomain maps the response to its domain entity.
func (br BookingResponse) ToDomain(order uint) football.MatchBookingDetails {
	return football.MatchBookingDetails{
		TeamID:   stringToUint(br.IDTeam),
		PlayerID: stringPtrToUintPtr(br.IDPlayer),
		Order:    order,
		CoachID:  stringPtrToUintPtr(br.IDCoach),
		StaffID:  stringPtrToUintPtr(br.IDStaff),
		Card:     football.CardType(br.Card),
		Minute:   br.Minute,
		Period:   football.MatchPeriod(br.Period),
	}
}

// ToDomain maps each booking in order. FIFA records a second yellow card as
// a plain Yellow rather than the DoubleYellow that produces it, so a second
// Yellow for a player already booked here is promoted to DoubleYellow.
func (br BookingsResponse) ToDomain() []football.MatchBookingDetails {
	bookings := make([]football.MatchBookingDetails, len(br))
	yellowed := make(map[uint]bool)
	for i, booking := range br {
		b := booking.ToDomain(uint(i))
		if b.PlayerID != nil && b.Card == football.CardTypeYellow {
			if yellowed[*b.PlayerID] {
				b.Card = football.CardTypeDoubleYellow
			}
			yellowed[*b.PlayerID] = true
		}
		bookings[i] = b
	}

	return bookings
}

// ToDomain maps the response to its domain entity.
func (sr SubstitutionResponse) ToDomain(order uint) football.MatchSubstitutionDetails {
	return football.MatchSubstitutionDetails{
		TeamID:             stringToUint(sr.IDTeam),
		PlayerOffID:        stringToUint(sr.IDPlayerOff),
		PlayerOnID:         stringToUintPtr(sr.IDPlayerOn),
		Order:              order,
		Minute:             sr.Minute,
		Period:             football.MatchPeriod(sr.Period),
		Reason:             football.SubstitutionReason(sr.Reason),
		SubstitutePosition: football.PlayerPosition(sr.SubstitutePosition),
	}
}

// ToDomain maps the response to its domain entity.
func (sr SubstitutionsResponse) ToDomain() []football.MatchSubstitutionDetails {
	substitutions := make([]football.MatchSubstitutionDetails, len(sr))
	for i, substitution := range sr {
		substitutions[i] = substitution.ToDomain(uint(i))
	}

	return substitutions
}
