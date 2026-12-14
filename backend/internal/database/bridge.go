package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"almanaque/internal/database/entity"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

// GetSquadPlayer returns a team's squad entry for a player in a season, or an
// error wrapping football.ErrRecordNotFound when there is none.
func (p Postgres) GetSquadPlayer(ctx context.Context, teamID, playerID, seasonID uint) (football.SquadPlayer, error) {
	var m entity.SquadPlayer
	err := p.db.GetContext(ctx, &m,
		`SELECT * FROM squad_player WHERE team_id = $1 AND player_id = $2 AND season_id = $3`,
		teamID, playerID, seasonID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.SquadPlayer{}, fmt.Errorf("%w: squad_player team_id %d player_id %d season_id %d", football.ErrRecordNotFound, teamID, playerID, seasonID)
		}

		return football.SquadPlayer{}, err
	}

	return m.ToDomain(), nil
}

// GetSquadByTeamAndSeasonID returns every player a team registered for a
// season, by jersey number and with the players' names, or an error wrapping
// football.ErrRecordNotFound when the team has no squad that season.
func (p Postgres) GetSquadByTeamAndSeasonID(ctx context.Context, teamID, seasonID uint) (football.Squad, error) {
	var rows []entity.SquadPlayer
	if err := p.db.SelectContext(ctx, &rows,
		`SELECT * FROM squad_player WHERE team_id = $1 AND season_id = $2 ORDER BY jersey_num NULLS LAST, player_id`,
		teamID, seasonID); err != nil {
		return football.Squad{}, err
	}

	if len(rows) == 0 {
		return football.Squad{}, fmt.Errorf("%w: team_id %d season_id %d", football.ErrRecordNotFound, teamID, seasonID)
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

	squad := football.Squad{
		CompetitionID: season.CompetitionID,
		SeasonID:      seasonID,
		TeamID:        teamID,
		Players:       make([]football.SquadPlayer, len(rows)),
	}

	for i, row := range rows {
		squad.Players[i] = row.ToDomain()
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
