package fifa

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	MatchDetailsResponse struct {
		IdMatch              string             `json:"IdMatch"`
		IdStage              string             `json:"IdStage"`
		IdGroup              *string            `json:"IdGroup"`
		IdSeason             string             `json:"IdSeason"`
		IdCompetition        string             `json:"IdCompetition"`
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

	TeamSheetResponse struct {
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
	return football.MatchDetails{
		MatchKey: football.MatchKey{
			MatchID:       stringToUint(d.IdMatch),
			CompetitionID: stringToUint(d.IdCompetition),
			SeasonID:      stringToUint(d.IdSeason),
			StageID:       stringToUint(d.IdStage),
			GroupID:       stringPtrToUintPtr(d.IdGroup),
		},
		HomeTeam: d.HomeTeam.ToDomain(),
		AwayTeam: d.AwayTeam.ToDomain(),
	}
}

func (m TeamSheetResponse) ToDomain() football.TeamSheet {
	return football.TeamSheet{
		TeamID:        stringToUint(m.IdTeam),
		Coaches:       m.Coaches.ToDomain(),
		Players:       m.Players.ToDomain(),
		Staffs:        m.Staffs.ToDomain(),
		Goals:         m.Goals.ToDomain(),
		Bookings:      m.Bookings.ToDomain(),
		Substitutions: m.Substitutions.ToDomain(),
	}
}

func (cr CoachResponse) ToDomain() football.MatchCoachDetails {
	return football.MatchCoachDetails{
		CoachID:     cr.IdCoach,
		CountryCode: cr.IdCountry,
		Name:        cr.Name.Value(),
		Alias:       cr.Alias.Value(),
		Role:        cr.Role,
	}
}

func (cr CoachesResponse) ToDomain() []football.MatchCoachDetails {
	coaches := make([]football.MatchCoachDetails, len(cr))
	for i, coach := range cr {
		coaches[i] = coach.ToDomain()
	}

	return coaches
}

func (sr StaffResponse) ToDomain() football.MatchStaffDetails {
	return football.MatchStaffDetails{
		StaffID:     sr.IdStaff,
		CountryCode: sr.IdCountry,
		Role:        sr.Role,
		Name:        sr.Name.Value(),
		Alias:       sr.Alias.Value(),
	}
}

func (sr StaffsResponse) ToDomain() []football.MatchStaffDetails {
	staffs := make([]football.MatchStaffDetails, len(sr))
	for i, staff := range sr {
		staffs[i] = staff.ToDomain()
	}

	return staffs
}

func (pdr PlayerDetailResponse) ToDomain(order uint) football.MatchPlayerDetails {
	return football.MatchPlayerDetails{
		Order:       order,
		PlayerID:    stringToUint(pdr.IdPlayer),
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
		players[i] = player.ToDomain(uint(i))
	}

	return players
}

func (gr GoalResponse) ToDomain(order uint) football.MatchGoalDetails {
	return football.MatchGoalDetails{
		TeamID:         stringToUint(gr.IdTeam),
		PlayerID:       stringToUint(gr.IdPlayer),
		Order:          order,
		Type:           football.GoalType(gr.Type),
		AssistPlayerID: stringPtrToUintPtr(gr.IdAssistPlayer),
		Minute:         gr.Minute,
		Period:         football.MatchPeriod(gr.Period),
	}
}

func (gr GoalsResponse) ToDomain() []football.MatchGoalDetails {
	goals := make([]football.MatchGoalDetails, len(gr))
	for i, goal := range gr {
		goals[i] = goal.ToDomain(uint(i))
	}

	return goals
}

func (br BookingResponse) ToDomain(order uint) football.MatchBookingDetails {
	return football.MatchBookingDetails{
		TeamID:   stringToUint(br.IdTeam),
		PlayerID: stringPtrToUintPtr(br.IdPlayer),
		Order:    order,
		CoachID:  stringPtrToUintPtr(br.IdCoach),
		StaffID:  stringPtrToUintPtr(br.IdStaff),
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

func (sr SubstitutionResponse) ToDomain(order uint) football.MatchSubstitutionDetails {
	return football.MatchSubstitutionDetails{
		TeamID:             stringToUint(sr.IdTeam),
		PlayerOffID:        stringToUint(sr.IdPlayerOff),
		PlayerOnID:         stringToUintPtr(sr.IdPlayerOn),
		Order:              order,
		Minute:             sr.Minute,
		Period:             football.MatchPeriod(sr.Period),
		Reason:             football.SubstitutionReason(sr.Reason),
		SubstitutePosition: football.PlayerPosition(sr.SubstitutePosition),
	}
}

func (sr SubstitutionsResponse) ToDomain() []football.MatchSubstitutionDetails {
	substitutions := make([]football.MatchSubstitutionDetails, len(sr))
	for i, substitution := range sr {
		substitutions[i] = substitution.ToDomain(uint(i))
	}

	return substitutions
}
