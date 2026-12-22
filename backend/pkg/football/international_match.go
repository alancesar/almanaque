package football

var (
	// successors maps the country code of a team that no longer exists to the one
	// of the team that FIFA gives its history to. It is the full list of FIFA's
	// GET /internationalMatches/teams/all?includeInheritance=true for both genders
	// (BequeatherTeamIds, December 2026), less the teams that share the code of
	// their heir (Burma and Myanmar, France B and France).
	successors = map[string]string{
		"FRG": "GER",
		"URS": "RUS", "CIS": "RUS",
		"YUG": "SRB", "SCG": "SRB",
		"TCH": "CZE", "RCS": "CZE",
		"FIS": "IRL", "EIR": "NIR",
		"UVO": "BFA", "DAH": "BEN", "RHO": "ZIM",
		"ANT": "CUW", "INH": "IDN", "ROC": "CHN", "TWN": "TPE", "WSM": "SAM",
	}
)

type (
	// InternationalMatch is a match between two national teams in any
	// competition, friendlies included, as FIFA's record of international
	// matches has it. Most of them are not stored matches.
	InternationalMatch struct {
		// MatchID is set only for a match with details stored here.
		MatchID *uint `json:"match_id,omitempty"`
		// Date is the local date, as YYYY-MM-DD: FIFA sends no time.
		Date            string              `json:"date"`
		CompetitionName string              `json:"competition_name"`
		SeasonName      string              `json:"season_name"`
		StageName       string              `json:"stage_name"`
		StadiumName     string              `json:"stadium_name"`
		HomeTeam        InternationalTeam   `json:"home_team"`
		AwayTeam        InternationalTeam   `json:"away_team"`
		Score           InternationalScore  `json:"score"`
		PenaltyShootout *InternationalScore `json:"penalty_shootout_score,omitempty"`
		ResultType      ResultType          `json:"result_type"`
		Status          MatchStatus         `json:"-"`
	}

	// InternationalTeam is a side of an InternationalMatch. It can be a team
	// that no longer exists, with its own ID and country code: Germany's matches
	// include West Germany's.
	InternationalTeam struct {
		TeamID      uint   `json:"team_id"`
		CountryCode string `json:"country_code"`
		Name        string `json:"name"`
	}

	// InternationalScore is the goals of each side.
	InternationalScore struct {
		Home uint `json:"home"`
		Away uint `json:"away"`
	}

	// InternationalHeadToHead is the record between two national teams over
	// every match FIFA has of them. A shootout counts as a draw, as in
	// HeadToHead.
	InternationalHeadToHead struct {
		TeamA         InternationalSide `json:"team_a"`
		TeamB         InternationalSide `json:"team_b"`
		MatchesPlayed uint              `json:"matches_played"`
		Draws         uint              `json:"draws"`
		// Matches holds the matches newest first, up to the limit asked for; the
		// other fields always cover all of them.
		Matches []InternationalMatch `json:"matches"`
	}

	// InternationalSide is one team's record in an InternationalHeadToHead.
	InternationalSide struct {
		Team  Team `json:"team"`
		Wins  uint `json:"wins"`
		Goals uint `json:"goals"`
	}
)

// Represents reports whether t played as team or as one whose history team
// inherited.
func (t InternationalTeam) Represents(team Team) bool {
	return t.TeamID == team.TeamID ||
		t.CountryCode != "" && (t.CountryCode == team.CountryCode || successors[t.CountryCode] == team.CountryCode)
}
