package football

type (
	// TeamMatchResult is one played match seen from one team's side: the raw
	// material for a team's record across editions.
	TeamMatchResult struct {
		Team       Team   `json:"team"`
		SeasonID   uint   `json:"season_id"`
		StageName  string `json:"stage_name"`
		StageOrder uint   `json:"stage_order"`
		// GoalsFor and GoalsAgainst are the regular score of the match.
		GoalsFor     uint `json:"goals_for"`
		GoalsAgainst uint `json:"goals_against"`
		// ShootoutWon tells whether the team won the match on penalties.
		ShootoutWon bool `json:"shootout_won"`
	}

	// TeamRecord is a team's tally over a set of played matches. A match
	// settled on penalties counts as a draw; Points are 3 per win and 1 per
	// draw, one convention for every edition rather than FIFA's own table.
	TeamRecord struct {
		Played       uint `json:"played"`
		Won          uint `json:"won"`
		Drawn        uint `json:"drawn"`
		Lost         uint `json:"lost"`
		GoalsFor     uint `json:"goals_for"`
		GoalsAgainst uint `json:"goals_against"`
		Points       uint `json:"points"`
	}

	// TeamSummary is a team's record across every edition of a competition.
	TeamSummary struct {
		Team
		TeamRecord
		// Editions is how many editions the team played.
		Editions uint `json:"editions"`
		// Titles is how many editions the team won.
		Titles uint `json:"titles"`
		// LastTitleYear is the year of the latest title, 0 without titles.
		LastTitleYear uint `json:"last_title_year"`
	}

	// TeamEdition is a team's campaign in one edition.
	TeamEdition struct {
		TeamRecord
		// Team is the team that played it, which can be one the team inherited:
		// West Germany in 1974, for Germany.
		Team     Team      `json:"team"`
		SeasonID uint      `json:"season_id"`
		Year     uint      `json:"year"`
		Hosts    []Country `json:"hosts"`
		// Stage is the name of the furthest stage the team played, leaving
		// the third-place match aside.
		Stage    string `json:"stage"`
		Champion bool   `json:"champion"`
		// RunnerUp tells whether the team lost the final or, in an edition
		// without one, finished second in the final league round.
		RunnerUp bool `json:"runner_up"`
	}

	// TeamHistory is a team's record in a competition, edition by edition,
	// newest first.
	TeamHistory struct {
		TeamSummary
		Seasons []TeamEdition `json:"seasons"`
	}
)
