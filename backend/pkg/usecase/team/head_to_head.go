package team

import (
	"context"
	"fmt"
	"math"
	"sort"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

const (
	defaultHeadToHeadRecentLimit = 10
	maxHeadToHeadRecentLimit     = 50
	headToHeadFormLimit          = 5
	headToHeadTopScorersLimit    = 5

	formWin  = "W"
	formDraw = "D"
	formLoss = "L"
)

type (
	// HeadToHeadReader reads the teams, competitions, played matches and goal
	// tallies needed to assemble a head-to-head record.
	HeadToHeadReader interface {
		GetTeamByID(ctx context.Context, teamID uint) (football.Team, error)
		GetCompetitionByID(ctx context.Context, competitionID uint) (football.Competition, error)
		ListHeadToHeadMatches(ctx context.Context, teamAID, teamBID uint, competitionID *uint, gender football.Gender, ageType football.AgeType) ([]football.HeadToHeadMatch, error)
		ListHeadToHeadTopScorers(ctx context.Context, teamAID, teamBID uint, matchIDs []uint, limit uint) ([]football.HeadToHeadTopScorer, error)
		ListTeamHeirs(ctx context.Context) (football.TeamHeirs, error)
	}

	// GetHeadToHead builds the historical record between two teams across
	// stored played matches.
	GetHeadToHead struct {
		r HeadToHeadReader
	}
)

// NewGetHeadToHead wires a GetHeadToHead from its repository.
func NewGetHeadToHead(r HeadToHeadReader) *GetHeadToHead {
	return &GetHeadToHead{
		r: r,
	}
}

// Execute validates the team pair and optional filters, then returns the
// aggregated head-to-head history between TeamAID and TeamBID, the matches of
// the teams each inherited included.
func (uc GetHeadToHead) Execute(ctx context.Context, filter football.HeadToHeadFilter) (football.HeadToHead, error) {
	recentLimit, err := resolveRecentLimit(filter.RecentLimit)
	if err != nil {
		return football.HeadToHead{}, err
	}

	if filter.TeamAID == filter.TeamBID {
		return football.HeadToHead{}, fmt.Errorf("%w: team_a and team_b must be different", apperr.ErrInvalidInput)
	}

	teamA, err := uc.r.GetTeamByID(ctx, filter.TeamAID)
	if err != nil {
		return football.HeadToHead{}, err
	}

	teamB, err := uc.r.GetTeamByID(ctx, filter.TeamBID)
	if err != nil {
		return football.HeadToHead{}, err
	}

	gender, err := resolveMatchupGender(teamA.Gender, teamB.Gender)
	if err != nil {
		return football.HeadToHead{}, err
	}

	ageType, err := resolveMatchupAgeType(teamA.AgeType, teamB.AgeType)
	if err != nil {
		return football.HeadToHead{}, err
	}

	if err := uc.validateCompetition(ctx, filter.CompetitionID, gender, ageType); err != nil {
		return football.HeadToHead{}, err
	}

	matches, err := uc.r.ListHeadToHeadMatches(ctx, filter.TeamAID, filter.TeamBID, filter.CompetitionID, gender, ageType)
	if err != nil {
		return football.HeadToHead{}, err
	}

	heirs, err := uc.r.ListTeamHeirs(ctx)
	if err != nil {
		return football.HeadToHead{}, err
	}

	topScorers, err := uc.loadTopScorers(ctx, filter.TeamAID, filter.TeamBID, matches)
	if err != nil {
		return football.HeadToHead{}, err
	}

	return buildHeadToHead(teamA, teamB, matches, heirs, topScorers, recentLimit), nil
}

func (uc GetHeadToHead) validateCompetition(
	ctx context.Context,
	competitionID *uint,
	teamGender football.Gender,
	teamAgeType football.AgeType,
) error {
	if competitionID == nil {
		return nil
	}

	comp, err := uc.r.GetCompetitionByID(ctx, *competitionID)
	if err != nil {
		return err
	}

	if isKnownGender(teamGender) && isKnownGender(comp.Gender) && comp.Gender != teamGender {
		return fmt.Errorf("%w: competition gender %s does not match teams gender %s",
			apperr.ErrInvalidInput, comp.Gender, teamGender)
	}

	if teamAgeType.IsKnown() && comp.AgeType.IsKnown() && comp.AgeType != teamAgeType {
		return fmt.Errorf("%w: competition age type %s does not match teams age type %s",
			apperr.ErrInvalidInput, comp.AgeType, teamAgeType)
	}

	return nil
}

func (uc GetHeadToHead) loadTopScorers(ctx context.Context, teamAID, teamBID uint, matches []football.HeadToHeadMatch) ([]football.HeadToHeadTopScorer, error) {
	if len(matches) == 0 {
		return []football.HeadToHeadTopScorer{}, nil
	}

	matchIDs := make([]uint, len(matches))
	for i, m := range matches {
		matchIDs[i] = m.MatchID
	}

	return uc.r.ListHeadToHeadTopScorers(ctx, teamAID, teamBID, matchIDs, headToHeadTopScorersLimit)
}

func resolveRecentLimit(limit *uint) (int, error) {
	if limit == nil {
		return defaultHeadToHeadRecentLimit, nil
	}

	if *limit == 0 || *limit > maxHeadToHeadRecentLimit {
		return 0, fmt.Errorf("%w: limit must be between 1 and %d", apperr.ErrInvalidInput, maxHeadToHeadRecentLimit)
	}

	return int(*limit), nil
}

func resolveMatchupGender(a, b football.Gender) (football.Gender, error) {
	aKnown := isKnownGender(a)
	bKnown := isKnownGender(b)

	switch {
	case aKnown && bKnown && a != b:
		return football.UnknownGender, fmt.Errorf("%w: teams have different genders (%s vs %s)", apperr.ErrInvalidInput, a, b)
	case aKnown:
		return a, nil
	case bKnown:
		return b, nil
	default:
		return football.UnknownGender, nil
	}
}

func isKnownGender(g football.Gender) bool {
	return g == football.Male || g == football.Female
}

func resolveMatchupAgeType(a, b football.AgeType) (football.AgeType, error) {
	aKnown := a.IsKnown()
	bKnown := b.IsKnown()

	switch {
	case aKnown && bKnown && a != b:
		return football.UnknownAgeType, fmt.Errorf("%w: teams have different age types (%s vs %s)", apperr.ErrInvalidInput, a, b)
	case aKnown:
		return a, nil
	case bKnown:
		return b, nil
	default:
		return football.UnknownAgeType, nil
	}
}

func buildHeadToHead(
	teamA, teamB football.Team,
	matches []football.HeadToHeadMatch,
	heirs football.TeamHeirs,
	topScorers []football.HeadToHeadTopScorer,
	recentLimit int,
) football.HeadToHead {
	if topScorers == nil {
		topScorers = []football.HeadToHeadTopScorer{}
	}

	h2h := football.HeadToHead{
		TeamA: football.HeadToHeadSide{
			Team: teamA,
			Form: make([]string, 0, min(headToHeadFormLimit, len(matches))),
		},
		TeamB: football.HeadToHeadSide{
			Team: teamB,
			Form: make([]string, 0, min(headToHeadFormLimit, len(matches))),
		},
		MatchesPlayed: uint(len(matches)),
		RecentMatches: []football.HeadToHeadMatch{},
		Competitions:  []football.HeadToHeadCompetition{},
		TopScorers:    topScorers,
	}

	if len(matches) == 0 {
		return h2h
	}

	compMap := make(map[uint]*football.HeadToHeadCompetition)
	for _, m := range matches {
		applyHeadToHeadMatch(&h2h, compMap, heirs, m)
	}

	h2h.TotalGoals = h2h.TeamA.GoalsFor + h2h.TeamB.GoalsFor
	h2h.GoalsPerMatch = roundTwoDecimals(float64(h2h.TotalGoals) / float64(len(matches)))
	h2h.LastMatch = new(matches[0])
	h2h.FirstMatch = new(matches[len(matches)-1])
	h2h.RecentMatches = matches[:min(recentLimit, len(matches))]
	h2h.Competitions = sortedCompetitions(compMap)

	return h2h
}

func applyHeadToHeadMatch(
	h2h *football.HeadToHead,
	compMap map[uint]*football.HeadToHeadCompetition,
	heirs football.TeamHeirs,
	m football.HeadToHeadMatch,
) {
	goalsA, goalsB := matchGoalsForSides(h2h.TeamA.Team.TeamID, heirs, m)

	h2h.TeamA.GoalsFor += goalsA
	h2h.TeamA.GoalsAgainst += goalsB
	h2h.TeamB.GoalsFor += goalsB
	h2h.TeamB.GoalsAgainst += goalsA

	if goalsB == 0 {
		h2h.TeamA.CleanSheets++
	}

	if goalsA == 0 {
		h2h.TeamB.CleanSheets++
	}

	comp := competitionBucket(compMap, m)
	comp.MatchesPlayed++
	comp.TeamAGoals += goalsA
	comp.TeamBGoals += goalsB

	switch {
	case goalsA > goalsB:
		h2h.TeamA.Wins++
		comp.TeamAWins++

		appendForm(&h2h.TeamA.Form, formWin)
		appendForm(&h2h.TeamB.Form, formLoss)
		recordBiggestWin(&h2h.TeamA.BiggestWin, m)
		recordBiggestWin(&h2h.BiggestWin, m)
	case goalsB > goalsA:
		h2h.TeamB.Wins++
		comp.TeamBWins++

		appendForm(&h2h.TeamA.Form, formLoss)
		appendForm(&h2h.TeamB.Form, formWin)
		recordBiggestWin(&h2h.TeamB.BiggestWin, m)
		recordBiggestWin(&h2h.BiggestWin, m)
	default:
		h2h.Draws++
		comp.Draws++

		appendForm(&h2h.TeamA.Form, formDraw)
		appendForm(&h2h.TeamB.Form, formDraw)
		recordShootoutWinner(h2h, heirs, m)
	}
}

func competitionBucket(compMap map[uint]*football.HeadToHeadCompetition, m football.HeadToHeadMatch) *football.HeadToHeadCompetition {
	if comp, ok := compMap[m.CompetitionID]; ok {
		return comp
	}

	comp := &football.HeadToHeadCompetition{
		CompetitionID: m.CompetitionID,
		Name:          m.CompetitionName,
	}
	compMap[m.CompetitionID] = comp

	return comp
}

func matchGoalsForSides(teamAID uint, heirs football.TeamHeirs, m football.HeadToHeadMatch) (uint, uint) {
	if heirs.Represents(m.HomeTeam.TeamID, teamAID) {
		return m.RegularScore.Home, m.RegularScore.Away
	}

	return m.RegularScore.Away, m.RegularScore.Home
}

func appendForm(form *[]string, outcome string) {
	if len(*form) < headToHeadFormLimit {
		*form = append(*form, outcome)
	}
}

func recordShootoutWinner(h2h *football.HeadToHead, heirs football.TeamHeirs, m football.HeadToHeadMatch) {
	if m.ResultType != football.ResultTypePenaltyShootout {
		return
	}

	winnerID := shootoutWinnerID(m)

	switch {
	case heirs.Represents(winnerID, h2h.TeamA.Team.TeamID):
		h2h.TeamA.PenaltyShootoutWins++
	case heirs.Represents(winnerID, h2h.TeamB.Team.TeamID):
		h2h.TeamB.PenaltyShootoutWins++
	}
}

func shootoutWinnerID(m football.HeadToHeadMatch) uint {
	if m.WinnerID != nil {
		return *m.WinnerID
	}

	if m.PenaltyShootoutScore == nil {
		return 0
	}

	switch {
	case m.PenaltyShootoutScore.Home > m.PenaltyShootoutScore.Away:
		return m.HomeTeam.TeamID
	case m.PenaltyShootoutScore.Away > m.PenaltyShootoutScore.Home:
		return m.AwayTeam.TeamID
	default:
		return 0
	}
}

func recordBiggestWin(slot **football.HeadToHeadMatch, candidate football.HeadToHeadMatch) {
	if *slot == nil || isBiggerWin(candidate, **slot) {
		*slot = new(candidate)
	}
}

func isBiggerWin(candidate, current football.HeadToHeadMatch) bool {
	cMargin, cGoals := winMetrics(candidate)
	curMargin, curGoals := winMetrics(current)

	switch {
	case cMargin != curMargin:
		return cMargin > curMargin
	case cGoals != curGoals:
		return cGoals > curGoals
	case !candidate.Date.Equal(current.Date):
		return candidate.Date.After(current.Date)
	default:
		return candidate.MatchID > current.MatchID
	}
}

func winMetrics(m football.HeadToHeadMatch) (uint, uint) {
	if m.RegularScore.Home >= m.RegularScore.Away {
		return m.RegularScore.Home - m.RegularScore.Away, m.RegularScore.Home
	}

	return m.RegularScore.Away - m.RegularScore.Home, m.RegularScore.Away
}

func sortedCompetitions(compMap map[uint]*football.HeadToHeadCompetition) []football.HeadToHeadCompetition {
	comps := make([]football.HeadToHeadCompetition, 0, len(compMap))
	for _, c := range compMap {
		comps = append(comps, *c)
	}

	sort.Slice(comps, func(i, j int) bool {
		a, b := comps[i], comps[j]

		switch {
		case a.MatchesPlayed != b.MatchesPlayed:
			return a.MatchesPlayed > b.MatchesPlayed
		case a.Name != b.Name:
			return a.Name < b.Name
		default:
			return a.CompetitionID < b.CompetitionID
		}
	})

	return comps
}

func roundTwoDecimals(v float64) float64 {
	const scale = 100

	return math.Round(v*scale) / scale
}
