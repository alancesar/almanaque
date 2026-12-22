package fifa

import "almanaque/pkg/football"

type (
	// InternationalMatchesResponse is what FIFA answers for the matches between
	// two teams. It has no paging.
	InternationalMatchesResponse struct {
		Matches []InternationalMatchResponse `json:"Matches"`
	}

	// InternationalMatchResponse is a match of FIFA's record of international
	// matches. IDMatch is null for most of them, and opaque text for others.
	InternationalMatchResponse struct {
		IDMatch           *string         `json:"IdMatch"`
		Date              string          `json:"Date"`
		CompetitionName   LocalizedString `json:"CompetitionName"`
		SeasonName        LocalizedString `json:"SeasonName"`
		StageName         LocalizedString `json:"StageName"`
		StadiumName       LocalizedString `json:"StadiumName"`
		TeamAID           string          `json:"TeamAId"`
		TeamBID           string          `json:"TeamBId"`
		TeamACountryCode  string          `json:"TeamACountryCode"`
		TeamBCountryCode  string          `json:"TeamBCountryCode"`
		TeamAName         LocalizedString `json:"TeamAName"`
		TeamBName         LocalizedString `json:"TeamBName"`
		TeamAScore        uint            `json:"TeamAScore"`
		TeamBScore        uint            `json:"TeamBScore"`
		TeamAPenaltyScore uint            `json:"TeamAPenaltyScore"`
		TeamBPenaltyScore uint            `json:"TeamBPenaltyScore"`
		ResultType        uint            `json:"ResultType"`
		MatchStatus       uint            `json:"MatchStatus"`
	}
)

// ToDomain maps the response to its domain entity. MatchID is FIFA's, whether
// or not the match is stored, and nil when it is not a number.
func (mr InternationalMatchResponse) ToDomain() football.InternationalMatch {
	match := football.InternationalMatch{
		Date:            mr.Date,
		CompetitionName: mr.CompetitionName.Value(),
		SeasonName:      mr.SeasonName.Value(),
		StageName:       mr.StageName.Value(),
		StadiumName:     mr.StadiumName.Value(),
		HomeTeam: football.InternationalTeam{
			TeamID:      stringToUint(mr.TeamAID),
			CountryCode: mr.TeamACountryCode,
			Name:        mr.TeamAName.Value(),
		},
		AwayTeam: football.InternationalTeam{
			TeamID:      stringToUint(mr.TeamBID),
			CountryCode: mr.TeamBCountryCode,
			Name:        mr.TeamBName.Value(),
		},
		Score:      football.InternationalScore{Home: mr.TeamAScore, Away: mr.TeamBScore},
		ResultType: football.ResultType(mr.ResultType),
		Status:     football.MatchStatus(mr.MatchStatus),
	}

	if id := stringPtrToUintPtr(mr.IDMatch); id != nil && *id != 0 {
		match.MatchID = id
	}

	if match.ResultType == football.ResultTypePenaltyShootout {
		match.PenaltyShootout = &football.InternationalScore{Home: mr.TeamAPenaltyScore, Away: mr.TeamBPenaltyScore}
	}

	return match
}
