package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"almanaque/internal/database/entity"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

const (
	// squadCTE is a team's squad in a season ($1 team, $2 season): FIFA's
	// squad_player list plus the players who played a match for the team and are
	// not in it, which the squads endpoint sometimes omits (Poland 1938). Those
	// take the shirt number and position of their latest match, and a zero shirt
	// number, FIFA's "unknown", reads as none. squad_player itself stays FIFA's
	// list.
	squadCTE = `
		squad AS (
			SELECT player_id, jersey_num, "position"
			FROM squad_player
			WHERE team_id = $1 AND season_id = $2
			UNION ALL
			(SELECT DISTINCT ON (mp.player_id) mp.player_id, NULLIF(mp.shirt_number, 0), mp."position"
			FROM match_player mp
			JOIN match m ON m.match_id = mp.match_id
			WHERE mp.team_id = $1 AND mp.season_id = $2
				AND NOT EXISTS (
					SELECT 1 FROM squad_player sp
					WHERE sp.team_id = $1 AND sp.season_id = $2 AND sp.player_id = mp.player_id)
			ORDER BY mp.player_id, m.date DESC, m.match_id DESC)
		)`

	// squadRowsQuery lists the squad of squadCTE by jersey number.
	squadRowsQuery = `WITH` + squadCTE + `
		SELECT $1::bigint AS team_id, player_id, $2::bigint AS season_id, jersey_num, "position"
		FROM squad
		ORDER BY jersey_num NULLS LAST, player_id`

	// squadPlayerStatsQuery derives, for each player of a team's squad ($1 team,
	// $2 season, $3 the played match status), the goals scored in played matches
	// (shootout kicks and own goals excluded, as in the season top scorers) and
	// whether they started and captained the team's last played match.
	squadPlayerStatsQuery = `WITH` + squadCTE + `,
		team_matches AS (
			SELECT match_id, date, match_number
			FROM match
			WHERE season_id = $2 AND match_status = $3 AND (home_team_id = $1 OR away_team_id = $1)
		),
		last_match AS (
			SELECT match_id FROM team_matches ORDER BY date DESC, match_number DESC, match_id DESC LIMIT 1
		)
		SELECT
			sp.player_id,
			(SELECT count(*) FROM match_goal mg
				WHERE mg.team_id = $1 AND mg.player_id = sp.player_id
					AND mg.match_id IN (SELECT match_id FROM team_matches)
					AND mg.period <> 'PenaltyShootout' AND mg.type <> 'Own') AS goals,
			EXISTS (SELECT 1 FROM match_player mp
				WHERE mp.match_id = (SELECT match_id FROM last_match) AND mp.team_id = $1
					AND mp.player_id = sp.player_id AND mp.status = 'Start') AS started,
			EXISTS (SELECT 1 FROM match_player mp
				WHERE mp.match_id = (SELECT match_id FROM last_match) AND mp.team_id = $1
					AND mp.player_id = sp.player_id AND mp.captain) AS captain
		FROM squad sp`
)

// GetSquadPlayer returns a team's squad entry for a player in a season, or an
// error wrapping apperr.ErrRecordNotFound when there is none.
func (p Postgres) GetSquadPlayer(ctx context.Context, teamID, playerID, seasonID uint) (football.SquadPlayer, error) {
	var m entity.SquadPlayer
	err := p.db.GetContext(ctx, &m,
		`SELECT * FROM squad_player WHERE team_id = $1 AND player_id = $2 AND season_id = $3`,
		teamID, playerID, seasonID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.SquadPlayer{}, fmt.Errorf("%w: squad_player team_id %d player_id %d season_id %d", apperr.ErrRecordNotFound, teamID, playerID, seasonID)
		}

		return football.SquadPlayer{}, err
	}

	return m.ToDomain(), nil
}

// GetSquadByTeamAndSeasonID returns every player a team registered for a
// season, by jersey number and with the players' names, plus the ones who played
// for it though FIFA's squad list omits them, or an error wrapping
// apperr.ErrRecordNotFound when the team has neither that season.
func (p Postgres) GetSquadByTeamAndSeasonID(ctx context.Context, teamID, seasonID uint) (football.Squad, error) {
	var rows []entity.SquadPlayer
	if err := p.db.SelectContext(ctx, &rows,
		squadRowsQuery, teamID, seasonID); err != nil {
		return football.Squad{}, err
	}

	if len(rows) == 0 {
		return football.Squad{}, fmt.Errorf("%w: team_id %d season_id %d", apperr.ErrRecordNotFound, teamID, seasonID)
	}

	season, err := p.GetSeasonByID(ctx, seasonID)
	if err != nil {
		return football.Squad{}, err
	}

	playerIDs := make([]uint, len(rows))
	for i, row := range rows {
		playerIDs[i] = row.PlayerID
	}

	players, err := p.playersByID(ctx, playerIDs)
	if err != nil {
		return football.Squad{}, err
	}

	var stats []entity.SquadPlayerStat
	if err := p.db.SelectContext(ctx, &stats, squadPlayerStatsQuery, teamID, seasonID, football.MatchStatusPlayed.String()); err != nil {
		return football.Squad{}, err
	}

	statsByPlayer := make(map[uint]entity.SquadPlayerStat, len(stats))
	for _, stat := range stats {
		statsByPlayer[stat.PlayerID] = stat
	}

	squad := football.Squad{
		CompetitionID: season.CompetitionID,
		SeasonID:      seasonID,
		TeamID:        teamID,
		Players:       make([]football.SquadPlayer, len(rows)),
	}

	for i, row := range rows {
		squad.Players[i] = statsByPlayer[row.PlayerID].Apply(row.ToDomain())
		if player, ok := players[row.PlayerID]; ok {
			squad.Players[i].Player = player
		}
	}

	return squad, nil
}

// SaveSquadPlayer stores the squad player; a row that already exists is left
// untouched.
func (p Postgres) SaveSquadPlayer(ctx context.Context, squadPlayer football.SquadPlayer) error {
	m := entity.NewSquadPlayer(squadPlayer)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO squad_player (team_id, player_id, season_id, jersey_num, "position")
		VALUES (:team_id, :player_id, :season_id, :jersey_num, :position)
		ON CONFLICT (team_id, player_id, season_id) DO NOTHING`, m)

	return err
}

// SaveSquadPlayers stores squad entries in a single transaction; rows that
// already exist are left untouched.
func (p Postgres) SaveSquadPlayers(ctx context.Context, squadPlayers []football.SquadPlayer) error {
	if len(squadPlayers) == 0 {
		return nil
	}

	rows := make([]entity.SquadPlayer, len(squadPlayers))
	for i, sp := range squadPlayers {
		rows[i] = entity.NewSquadPlayer(sp)
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO squad_player (team_id, player_id, season_id, jersey_num, "position")
			VALUES (:team_id, :player_id, :season_id, :jersey_num, :position)
			ON CONFLICT (team_id, player_id, season_id) DO NOTHING`, rows)
	})
}

// SaveSeasonHostTeams stores the teams hosting the season in a single
// transaction; rows already stored are left untouched.
func (p Postgres) SaveSeasonHostTeams(ctx context.Context, seasonID uint, teamIDs []uint) error {
	if len(teamIDs) == 0 {
		return nil
	}

	rows := make([]entity.SeasonHostTeam, len(teamIDs))
	for i, teamID := range teamIDs {
		rows[i] = entity.SeasonHostTeam{SeasonID: seasonID, TeamID: teamID}
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO season_host_team (season_id, team_id)
			VALUES (:season_id, :team_id)
			ON CONFLICT (season_id, team_id) DO NOTHING`, rows)
	})
}

// SaveSeasonQualifiedTeams stores the teams FIFA lists as qualified for the
// season in a single transaction; rows already stored are left untouched.
func (p Postgres) SaveSeasonQualifiedTeams(ctx context.Context, seasonID uint, teamIDs []uint) error {
	if len(teamIDs) == 0 {
		return nil
	}

	rows := make([]entity.SeasonQualifiedTeam, len(teamIDs))
	for i, teamID := range teamIDs {
		rows[i] = entity.SeasonQualifiedTeam{SeasonID: seasonID, TeamID: teamID}
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO season_qualified_team (season_id, team_id)
			VALUES (:season_id, :team_id)
			ON CONFLICT (season_id, team_id) DO NOTHING`, rows)
	})
}

// SaveCoaches stores the coaches of a season in a single transaction, replacing the
// data of one already stored (FIFA corrects names and roles).
func (p Postgres) SaveCoaches(ctx context.Context, coaches []football.Coach) error {
	type coachKey struct {
		seasonID, teamID, coachID uint
	}

	rows := dedupeByKey(coaches, func(c football.Coach) coachKey {
		return coachKey{seasonID: c.SeasonID, teamID: c.TeamID, coachID: c.CoachID}
	}, entity.NewCoach)
	if len(rows) == 0 {
		return nil
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO coach (season_id, team_id, coach_id, name, birth_date, country_code, role, join_date, created_at, updated_at)
			VALUES (:season_id, :team_id, :coach_id, :name, :birth_date, :country_code, :role, :join_date, now(), now())
			ON CONFLICT (season_id, team_id, coach_id) DO UPDATE SET
				name = EXCLUDED.name, birth_date = EXCLUDED.birth_date, country_code = EXCLUDED.country_code,
				role = EXCLUDED.role, join_date = EXCLUDED.join_date, updated_at = now()`, rows)
	})
}

// ListCoachesByTeamAndSeasonID returns a team's coaches in a season, the manager
// first and then the assistants by name; empty when FIFA listed none.
func (p Postgres) ListCoachesByTeamAndSeasonID(ctx context.Context, teamID, seasonID uint) ([]football.Coach, error) {
	var rows []entity.Coach
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT * FROM coach WHERE team_id = $1 AND season_id = $2
		ORDER BY (role = 'Manager') DESC, name, coach_id`, teamID, seasonID); err != nil {
		return nil, err
	}

	coaches := make([]football.Coach, len(rows))
	for i, row := range rows {
		coaches[i] = row.ToDomain()
	}

	return coaches, nil
}

// listSeasonHosts returns, by season ID, the countries of the teams hosting
// each season of the competition.
func (p Postgres) listSeasonHosts(ctx context.Context, competitionID uint) (map[uint][]football.Country, error) {
	var rows []entity.SeasonHostTeam
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT h.* FROM season_host_team h
		JOIN season s ON s.season_id = h.season_id
		WHERE s.competition_id = $1
		ORDER BY h.season_id, h.team_id`, competitionID); err != nil {
		return nil, err
	}

	teamIDs := make([]uint, len(rows))
	for i, row := range rows {
		teamIDs[i] = row.TeamID
	}

	teams, err := p.teamsByID(ctx, teamIDs)
	if err != nil {
		return nil, err
	}

	codes := make([]string, 0, len(teams))
	for _, team := range teams {
		codes = append(codes, team.CountryCode)
	}

	countries, err := p.countriesByCode(ctx, codes)
	if err != nil {
		return nil, err
	}

	hosts := make(map[uint][]football.Country)
	for _, row := range rows {
		if country, ok := countries[teams[row.TeamID].CountryCode]; ok {
			hosts[row.SeasonID] = append(hosts[row.SeasonID], country)
		}
	}

	return hosts, nil
}
