package fifa

import (
	"time"

	"almanaque/pkg/football"
)

type (
	// MatchDetailsResponse is FIFA's match details payload.
	MatchDetailsResponse struct {
		MatchKeyResponse
		CompetitionName      LocalizedString    `json:"CompetitionName"`
		SeasonName           LocalizedString    `json:"SeasonName"`
		StageName            LocalizedString    `json:"StageName"`
		GroupName            LocalizedString    `json:"GroupName"`
		Stadium              StadiumResponse    `json:"Stadium"`
		ResultType           uint               `json:"ResultType"`
		MatchDay             string             `json:"MatchDay"`
		MatchNumber          uint               `json:"MatchNumber"`
		MatchStatus          uint               `json:"MatchStatus"`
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
		MatchTeamResponse
		Coaches       []CoachResponse        `json:"Coaches"`
		Players       []PlayerDetailResponse `json:"Players"`
		Staffs        []StaffResponse        `json:"Staffs"`
		Goals         []GoalResponse         `json:"Goals"`
		Bookings      BookingsResponse       `json:"Bookings"`
		Substitutions []SubstitutionResponse `json:"Substitutions"`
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

	// TeamMemberResponse holds the common fields FIFA sends for non-playing
	// team members (coaches and staff) on a team sheet.
	TeamMemberResponse struct {
		IDCountry  string          `json:"IdCountry"`
		PictureURL *string         `json:"PictureUrl"`
		Name       LocalizedString `json:"Name"`
		Alias      LocalizedString `json:"Alias"`
		Role       uint            `json:"Role"`
	}

	// CoachResponse is FIFA's coach payload.
	CoachResponse struct {
		TeamMemberResponse
		IDCoach       string `json:"IdCoach"`
		SpecialStatus *uint  `json:"SpecialStatus"`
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
		TeamMemberResponse
		IDStaff string `json:"IdStaff"`
	}

	// MatchEventResponse holds the common team/minute/period fields FIFA sends
	// on team-sheet match events (goals, bookings, substitutions).
	MatchEventResponse struct {
		IDTeam string `json:"IdTeam"`
		Minute string `json:"Minute"`
		Period uint   `json:"Period"`
	}

	// GoalResponse is FIFA's goal payload.
	GoalResponse struct {
		MatchEventResponse
		Type           uint    `json:"Type"`
		IDPlayer       string  `json:"IdPlayer"`
		IDAssistPlayer *string `json:"IdAssistPlayer"`
	}

	// BookingResponse is FIFA's booking payload.
	BookingResponse struct {
		MatchEventResponse
		Card     uint    `json:"Card"`
		IDPlayer *string `json:"IdPlayer"`
		IDCoach  *string `json:"IdCoach"`
		IDStaff  *string `json:"IdStaff"`
	}

	// SubstitutionResponse is FIFA's substitution payload.
	SubstitutionResponse struct {
		MatchEventResponse
		Reason             uint            `json:"Reason"`
		SubstitutePosition uint            `json:"SubstitutePosition"`
		IDPlayerOff        string          `json:"IdPlayerOff"`
		IDPlayerOn         string          `json:"IdPlayerOn"`
		PlayerOffName      LocalizedString `json:"PlayerOffName"`
		PlayerOnName       LocalizedString `json:"PlayerOnName"`
	}

	// BookingsResponse is a list of BookingResponse.
	BookingsResponse []BookingResponse
)

// ToDomain maps the response to its domain entity.
func (d MatchDetailsResponse) ToDomain() football.MatchDetails {
	return football.MatchDetails{
		MatchKey:  d.toMatchKey(),
		HomeTeam:  d.HomeTeam.ToDomain(),
		AwayTeam:  d.AwayTeam.ToDomain(),
		Officials: mapSlice[football.MatchOfficial](d.Officials),
	}
}

// ToDomain maps the response to its domain entity.
func (or OfficialResponse) ToDomain() football.MatchOfficial {
	return football.MatchOfficial{
		OfficialID:  stringToUint(or.OfficialID),
		Type:        football.OfficialType(or.OfficialType),
		Name:        or.Name.Value(),
		ShortName:   or.NameShort.Value(),
		CountryCode: or.IDCountry,
	}
}

// ToDomain maps the response to its domain entity.
func (m TeamSheetResponse) ToDomain() football.TeamSheet {
	return football.TeamSheet{
		TeamID:        stringToUint(m.IDTeam),
		Coaches:       mapSlice[football.MatchCoachDetails](m.Coaches),
		Players:       mapIndexed[football.MatchPlayerDetails](m.Players),
		Staffs:        mapSlice[football.MatchStaffDetails](m.Staffs),
		Goals:         mapIndexed[football.MatchGoalDetails](m.Goals),
		Bookings:      m.Bookings.ToDomain(),
		Substitutions: mapIndexed[football.MatchSubstitutionDetails](m.Substitutions),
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
func (gr GoalResponse) ToDomain(order uint) football.MatchGoalDetails {
	return football.MatchGoalDetails{
		MatchEvent:           gr.toMatchEvent(order),
		PlayerID:             stringToUint(gr.IDPlayer),
		Type:                 football.GoalType(gr.Type),
		ConcededGoalkeeperID: stringPtrToUintPtr(gr.IDAssistPlayer),
	}
}

// ToDomain maps the response to its domain entity.
func (br BookingResponse) ToDomain(order uint) football.MatchBookingDetails {
	return football.MatchBookingDetails{
		MatchEvent: br.toMatchEvent(order),
		PlayerID:   stringPtrToUintPtr(br.IDPlayer),
		CoachID:    stringPtrToUintPtr(br.IDCoach),
		StaffID:    stringPtrToUintPtr(br.IDStaff),
		Card:       football.CardType(br.Card),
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
		MatchEvent:         sr.toMatchEvent(order),
		PlayerOffID:        stringToUintPtr(sr.IDPlayerOff),
		PlayerOnID:         stringToUintPtr(sr.IDPlayerOn),
		Reason:             football.SubstitutionReason(sr.Reason),
		SubstitutePosition: football.PlayerPosition(sr.SubstitutePosition),
	}
}

func (me MatchEventResponse) toMatchEvent(order uint) football.MatchEvent {
	return football.MatchEvent{
		TeamID: stringToUint(me.IDTeam),
		Order:  order,
		Minute: me.Minute,
		Period: football.MatchPeriod(me.Period),
	}
}
