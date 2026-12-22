package database

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"almanaque/internal/database/entity"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

// HasMatchDetails reports whether match details (at least one team-sheet
// player) are already stored for the given match.
func (p Postgres) HasMatchDetails(ctx context.Context, matchID uint) (bool, error) {
	var exists bool
	if err := p.db.GetContext(ctx, &exists, `SELECT EXISTS(SELECT 1 FROM match_player WHERE match_id = $1)`, matchID); err != nil {
		return false, err
	}

	return exists, nil
}

// GetMatchDetails returns both team sheets of a match, or an error wrapping
// apperr.ErrRecordNotFound when the match is unknown.
func (p Postgres) GetMatchDetails(ctx context.Context, matchID uint) (football.MatchDetails, error) {
	match, err := p.GetMatchByID(ctx, matchID)
	if err != nil {
		if errors.Is(err, apperr.ErrRecordNotFound) {
			return football.MatchDetails{}, fmt.Errorf("%w: match_id %d", apperr.ErrRecordNotFound, matchID)
		}

		return football.MatchDetails{}, err
	}

	var players []entity.MatchPlayer
	if err := p.db.SelectContext(ctx, &players, `SELECT * FROM match_player WHERE match_id = $1 ORDER BY sequence`, matchID); err != nil {
		return football.MatchDetails{}, err
	}

	if len(players) == 0 {
		return football.MatchDetails{}, fmt.Errorf("%w: match_id %d", apperr.ErrRecordNotFound, matchID)
	}

	var bookings []entity.MatchBooking
	if err := p.db.SelectContext(ctx, &bookings, `SELECT * FROM match_booking WHERE match_id = $1 ORDER BY sequence`, matchID); err != nil {
		return football.MatchDetails{}, err
	}

	var goals []entity.MatchGoal
	if err := p.db.SelectContext(ctx, &goals, `SELECT * FROM match_goal WHERE match_id = $1 ORDER BY sequence`, matchID); err != nil {
		return football.MatchDetails{}, err
	}

	var substitutions []entity.MatchSubstitution
	if err := p.db.SelectContext(ctx, &substitutions, `SELECT * FROM match_substitution WHERE match_id = $1 ORDER BY sequence`, matchID); err != nil {
		return football.MatchDetails{}, err
	}

	var officials []entity.MatchOfficial
	if err := p.db.SelectContext(ctx, &officials, `SELECT * FROM match_official WHERE match_id = $1 ORDER BY official_id`, matchID); err != nil {
		return football.MatchDetails{}, err
	}

	details := football.MatchDetails{
		MatchKey: football.MatchKey{
			MatchID:       match.MatchID,
			CompetitionID: match.CompetitionID,
			SeasonID:      match.SeasonID,
			StageID:       match.StageID,
			GroupID:       match.GroupID,
		},
		HomeTeam:  entity.InitTeamSheet(match.HomeTeam),
		AwayTeam:  entity.InitTeamSheet(match.AwayTeam),
		Officials: make([]football.MatchOfficial, len(officials)),
	}

	for i, official := range officials {
		details.Officials[i] = official.ToDomain()
	}

	// official_type is stored by name, so the crew is put in FIFA's order
	// (referee first, then the assistants, the fourth official and the VAR).
	slices.SortStableFunc(details.Officials, func(a, b football.MatchOfficial) int {
		return cmp.Compare(a.Type, b.Type)
	})

	appendPlayersInTeamSheet(players, &details)
	appendBookingsInTeamSheet(bookings, &details)
	appendGoalsInTeamSheet(goals, &details)
	appendSubstitutionsInTeamSheet(substitutions, &details)

	return details, nil
}

// ListStoredMatchIDs returns which of matchIDs are stored matches.
func (p Postgres) ListStoredMatchIDs(ctx context.Context, matchIDs []uint) ([]uint, error) {
	if len(matchIDs) == 0 {
		return []uint{}, nil
	}

	query, args, err := sqlx.In(`SELECT match_id FROM match WHERE match_id IN (?)`, matchIDs)
	if err != nil {
		return nil, err
	}

	var stored []uint
	if err := p.db.SelectContext(ctx, &stored, p.db.Rebind(query), args...); err != nil {
		return nil, err
	}

	return stored, nil
}

// ListHeadToHeadTopScorers returns up to limit top scorers across matchIDs, the
// goals for a team that teamA or teamB inherited counting for its heir,
// excluding own goals and penalty shootout kicks. An empty matchIDs slice or
// zero limit returns an empty slice.
func (p Postgres) ListHeadToHeadTopScorers(ctx context.Context, teamAID, teamBID uint, matchIDs []uint, limit uint) ([]football.HeadToHeadTopScorer, error) {
	if len(matchIDs) == 0 || limit == 0 {
		return []football.HeadToHeadTopScorer{}, nil
	}

	query, args, err := sqlx.In(`
		SELECT g.player_id, COALESCE(h.heir_team_id, g.player_team_id) AS team_id, count(*) AS goals
		FROM match_goal g
		LEFT JOIN team_heir h ON h.team_id = g.player_team_id AND h.heir_team_id IN (?, ?)
		WHERE match_id IN (?)
		  AND period IS DISTINCT FROM ?
		  AND type IS DISTINCT FROM ?
		GROUP BY g.player_id, COALESCE(h.heir_team_id, g.player_team_id)
		ORDER BY goals DESC, g.player_id
		LIMIT ?`,
		teamAID, teamBID, matchIDs, football.PenaltyShootout.String(), football.GoalTypeOwn.String(), limit)
	if err != nil {
		return nil, err
	}

	var rows []entity.HeadToHeadTopScorer
	if err := p.db.SelectContext(ctx, &rows, p.db.Rebind(query), args...); err != nil {
		return nil, err
	}

	playerIDs := make([]uint, len(rows))
	for i, row := range rows {
		playerIDs[i] = row.PlayerID
	}

	players, err := p.playersByID(ctx, playerIDs)
	if err != nil {
		return nil, err
	}

	scorers := make([]football.HeadToHeadTopScorer, len(rows))
	for i, row := range rows {
		scorers[i] = row.ToDomain(players[row.PlayerID])
	}

	return scorers, nil
}

// SaveMatchDetails stores the team sheets of both teams of a match atomically
// in a single transaction so a partial failure never leaves a match half-saved.
func (p Postgres) SaveMatchDetails(ctx context.Context, details football.MatchDetails) error {
	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		if err := p.saveTeamSheetTx(ctx, tx, details.MatchKey, details.HomeTeam); err != nil {
			return err
		}

		if err := p.saveTeamSheetTx(ctx, tx, details.MatchKey, details.AwayTeam); err != nil {
			return err
		}

		officials := make([]entity.MatchOfficial, len(details.Officials))
		for i, official := range details.Officials {
			officials[i] = entity.NewMatchOfficial(details.MatchKey, official)
		}

		return p.saveMatchOfficials(ctx, tx, officials)
	})
}

func (p Postgres) saveTeamSheetTx(ctx context.Context, tx *sqlx.Tx, mk football.MatchKey, team football.TeamSheet) error {
	key := entity.NewMatchDetailsKey(mk, team.TeamID)

	players := make([]entity.MatchPlayer, len(team.Players))
	for i, player := range team.Players {
		players[i] = entity.NewMatchPlayer(key, player)
	}

	if err := p.saveMatchPlayers(ctx, tx, players); err != nil {
		return err
	}

	goals := make([]entity.MatchGoal, len(team.Goals))
	for i, goal := range team.Goals {
		goals[i] = entity.NewMatchGoal(key, goal)
	}

	if err := p.saveMatchGoals(ctx, tx, goals); err != nil {
		return err
	}

	bookings := make([]entity.MatchBooking, 0, len(team.Bookings))
	for _, b := range team.Bookings {
		if b.PlayerID == nil {
			continue
		}

		bookings = append(bookings, entity.NewMatchBooking(key, b))
	}

	if err := p.saveMatchBookings(ctx, tx, bookings); err != nil {
		return err
	}

	return p.saveSubstitutions(ctx, tx, key, team.Substitutions)
}

func (p Postgres) saveMatchPlayers(ctx context.Context, tx *sqlx.Tx, rows []entity.MatchPlayer) error {
	return execBatch(ctx, tx, `
		INSERT INTO match_player (
			match_id, competition_id, season_id, stage_id, group_id, team_id, sequence,
			player_id, shirt_number, status, captain, "position", field_status, lineup_x, lineup_y
		) VALUES (
			:match_id, :competition_id, :season_id, :stage_id, :group_id, :team_id, :sequence,
			:player_id, :shirt_number, :status, :captain, :position, :field_status, :lineup_x, :lineup_y
		)
		ON CONFLICT (match_id, team_id, sequence, player_id) DO UPDATE SET
			competition_id = EXCLUDED.competition_id, season_id = EXCLUDED.season_id,
			stage_id = EXCLUDED.stage_id, group_id = EXCLUDED.group_id,
			shirt_number = EXCLUDED.shirt_number, status = EXCLUDED.status,
			captain = EXCLUDED.captain, "position" = EXCLUDED."position",
			field_status = EXCLUDED.field_status,
			lineup_x = EXCLUDED.lineup_x, lineup_y = EXCLUDED.lineup_y`, rows)
}

func (p Postgres) saveMatchGoals(ctx context.Context, tx *sqlx.Tx, rows []entity.MatchGoal) error {
	return execBatch(ctx, tx, `
		INSERT INTO match_goal (
			match_id, competition_id, season_id, stage_id, group_id, team_id, sequence,
			player_id, player_team_id, type, conceded_goalkeeper_id, minute, period
		) VALUES (
			:match_id, :competition_id, :season_id, :stage_id, :group_id, :team_id, :sequence,
			:player_id, :player_team_id, :type, :conceded_goalkeeper_id, :minute, :period
		)
		ON CONFLICT (match_id, team_id, sequence) DO UPDATE SET
			competition_id = EXCLUDED.competition_id, season_id = EXCLUDED.season_id,
			stage_id = EXCLUDED.stage_id, group_id = EXCLUDED.group_id,
			player_id = EXCLUDED.player_id, player_team_id = EXCLUDED.player_team_id,
			type = EXCLUDED.type, conceded_goalkeeper_id = EXCLUDED.conceded_goalkeeper_id,
			minute = EXCLUDED.minute, period = EXCLUDED.period`, rows)
}

func (p Postgres) saveMatchBookings(ctx context.Context, tx *sqlx.Tx, rows []entity.MatchBooking) error {
	return execBatch(ctx, tx, `
		INSERT INTO match_booking (
			match_id, competition_id, season_id, stage_id, group_id, team_id, sequence,
			player_id, card, minute, period
		) VALUES (
			:match_id, :competition_id, :season_id, :stage_id, :group_id, :team_id, :sequence,
			:player_id, :card, :minute, :period
		)
		ON CONFLICT (match_id, team_id, sequence) DO UPDATE SET
			competition_id = EXCLUDED.competition_id, season_id = EXCLUDED.season_id,
			stage_id = EXCLUDED.stage_id, group_id = EXCLUDED.group_id,
			player_id = EXCLUDED.player_id, card = EXCLUDED.card,
			minute = EXCLUDED.minute, period = EXCLUDED.period`, rows)
}

func (p Postgres) saveMatchSubstitutions(ctx context.Context, tx *sqlx.Tx, rows []entity.MatchSubstitution) error {
	return execBatch(ctx, tx, `
		INSERT INTO match_substitution (
			match_id, competition_id, season_id, stage_id, group_id, team_id, sequence,
			player_off_id, player_on_id, minute, period, reason, substitute_position
		) VALUES (
			:match_id, :competition_id, :season_id, :stage_id, :group_id, :team_id, :sequence,
			:player_off_id, :player_on_id, :minute, :period, :reason, :substitute_position
		)
		ON CONFLICT (match_id, team_id, sequence) DO UPDATE SET
			competition_id = EXCLUDED.competition_id, season_id = EXCLUDED.season_id,
			stage_id = EXCLUDED.stage_id, group_id = EXCLUDED.group_id,
			player_off_id = EXCLUDED.player_off_id, player_on_id = EXCLUDED.player_on_id,
			minute = EXCLUDED.minute, period = EXCLUDED.period, reason = EXCLUDED.reason,
			substitute_position = EXCLUDED.substitute_position`, rows)
}

// saveMatchOfficials stores the officials of a match. FIFA does not change them
// after publishing, so a conflict is only the same details saved again (event
// redelivery, or a payload without players) and the stored row is kept.
func (p Postgres) saveMatchOfficials(ctx context.Context, tx *sqlx.Tx, rows []entity.MatchOfficial) error {
	return execBatch(ctx, tx, `
		INSERT INTO match_official (
			match_id, competition_id, season_id, stage_id, group_id,
			official_id, official_type, name, short_name, country_code
		) VALUES (
			:match_id, :competition_id, :season_id, :stage_id, :group_id,
			:official_id, :official_type, :name, :short_name, :country_code
		)
		ON CONFLICT (match_id, official_id, official_type) DO NOTHING`, rows)
}

func appendPlayersInTeamSheet(players []entity.MatchPlayer, details *football.MatchDetails) {
	for _, player := range players {
		if player.TeamID == details.HomeTeam.TeamID {
			details.HomeTeam.Players = append(details.HomeTeam.Players, player.ToDomain())
		}

		if player.TeamID == details.AwayTeam.TeamID {
			details.AwayTeam.Players = append(details.AwayTeam.Players, player.ToDomain())
		}
	}
}

func appendBookingsInTeamSheet(bookings []entity.MatchBooking, details *football.MatchDetails) {
	for _, booking := range bookings {
		if booking.TeamID == details.HomeTeam.TeamID {
			details.HomeTeam.Bookings = append(details.HomeTeam.Bookings, booking.ToDomain())
		}

		if booking.TeamID == details.AwayTeam.TeamID {
			details.AwayTeam.Bookings = append(details.AwayTeam.Bookings, booking.ToDomain())
		}
	}
}

// appendGoalsInTeamSheet groups goals by the team whose Goals array FIFA
// nested them under (the row's team_id), not by the scorer's team: an own
// goal is listed under the credited team.
func appendGoalsInTeamSheet(goals []entity.MatchGoal, details *football.MatchDetails) {
	for _, goal := range goals {
		if goal.TeamID == details.HomeTeam.TeamID {
			details.HomeTeam.Goals = append(details.HomeTeam.Goals, goal.ToDomain())
		}

		if goal.TeamID == details.AwayTeam.TeamID {
			details.AwayTeam.Goals = append(details.AwayTeam.Goals, goal.ToDomain())
		}
	}
}

func appendSubstitutionsInTeamSheet(substitutions []entity.MatchSubstitution, details *football.MatchDetails) {
	for _, substitution := range substitutions {
		if substitution.TeamID == details.HomeTeam.TeamID {
			details.HomeTeam.Substitutions = append(details.HomeTeam.Substitutions, substitution.ToDomain())
		}

		if substitution.TeamID == details.AwayTeam.TeamID {
			details.AwayTeam.Substitutions = append(details.AwayTeam.Substitutions, substitution.ToDomain())
		}
	}
}
