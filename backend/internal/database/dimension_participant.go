package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"

	"almanaque/internal/database/entity"
	"almanaque/pkg/apperr"
	"almanaque/pkg/football"

	"github.com/jmoiron/sqlx"
)

const (
	// selectPlayers reads players with their curated names, for a PlayerListing.
	selectPlayers = `
		SELECT p.*, pm.name AS curated_name, pm.short_name AS curated_short_name, pm.full_name
		FROM player p
		LEFT JOIN player_metadata pm ON pm.player_id = p.player_id`
)

// GetTeamByID returns the team with the given ID, or an error wrapping
// apperr.ErrRecordNotFound when there is none.
func (p Postgres) GetTeamByID(ctx context.Context, teamID uint) (football.Team, error) {
	var m entity.Team
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM team WHERE team_id = $1`, teamID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Team{}, fmt.Errorf("%w: team_id %d", apperr.ErrRecordNotFound, teamID)
		}

		return football.Team{}, err
	}

	return m.ToDomain(), nil
}

// ListTeams returns stored teams ordered by name, optionally narrowed by
// gender, team type and age type.
func (p Postgres) ListTeams(ctx context.Context, filter football.TeamFilter) ([]football.Team, error) {
	var genderFilter string
	if filter.Gender != nil && (*filter.Gender == football.Male || *filter.Gender == football.Female) {
		genderFilter = filter.Gender.String()
	}

	var typeFilter string
	if filter.Type != nil {
		typeFilter = filter.Type.String()
	}

	var ageTypeFilter string
	if filter.AgeType != nil && filter.AgeType.IsKnown() {
		ageTypeFilter = filter.AgeType.String()
	}

	var rows []entity.Team
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT * FROM team
		WHERE ($1 = '' OR gender = $1)
		  AND ($2 = '' OR type = $2)
		  AND ($3 = '' OR age_type = $3)
		ORDER BY name, team_id`, genderFilter, typeFilter, ageTypeFilter); err != nil {
		return nil, err
	}

	teams := make([]football.Team, len(rows))
	for i, row := range rows {
		teams[i] = row.ToDomain()
	}

	return teams, nil
}

// ListTeamHeirs maps every team that no longer exists to the one that inherits
// its matches, whether they are stored or not.
func (p Postgres) ListTeamHeirs(ctx context.Context) (football.TeamHeirs, error) {
	var rows []struct {
		TeamID     uint `db:"team_id"`
		HeirTeamID uint `db:"heir_team_id"`
	}
	if err := p.db.SelectContext(ctx, &rows, `SELECT team_id, heir_team_id FROM team_heir`); err != nil {
		return nil, err
	}

	heirs := make(football.TeamHeirs, len(rows))
	for _, row := range rows {
		heirs[row.TeamID] = row.HeirTeamID
	}

	return heirs, nil
}

// SaveTeam stores the team; a row that already exists is left untouched.
func (p Postgres) SaveTeam(ctx context.Context, team football.Team) error {
	m := entity.NewTeam(team)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO team (team_id, country_code, association_code, confederation_code, name, display_name, short_name, gender, type, age_type, created_at, updated_at)
		VALUES (:team_id, :country_code, :association_code, :confederation_code, :name, :display_name, :short_name, :gender, :type, :age_type, now(), now())
		ON CONFLICT (team_id) DO NOTHING`, m)

	return err
}

// GetPlayerByID returns the player with the given ID, named by player_metadata
// when present, or an error wrapping
// apperr.ErrRecordNotFound when there is none.
func (p Postgres) GetPlayerByID(ctx context.Context, playerID uint) (football.Player, error) {
	var m entity.PlayerListing
	if err := p.db.GetContext(ctx, &m, selectPlayers+` WHERE p.player_id = $1`, playerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Player{}, fmt.Errorf("%w: player_id %d", apperr.ErrRecordNotFound, playerID)
		}

		return football.Player{}, err
	}

	return m.ToDomain(), nil
}

// SavePlayer stores the player; a row that already exists is left untouched.
func (p Postgres) SavePlayer(ctx context.Context, player football.Player) error {
	m := entity.NewPlayer(player)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO player (player_id, name, short_name, birth_date, weight, height, created_at, updated_at)
		VALUES (:player_id, :name, :short_name, :birth_date, :weight, :height, now(), now())
		ON CONFLICT (player_id) DO NOTHING`, m)

	return err
}

// SavePlayers stores players in a single transaction; rows that already exist
// are left untouched.
func (p Postgres) SavePlayers(ctx context.Context, players []football.Player) error {
	if len(players) == 0 {
		return nil
	}

	rows := make([]entity.Player, len(players))
	for i, pl := range players {
		rows[i] = entity.NewPlayer(pl)
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO player (player_id, name, short_name, birth_date, weight, height, created_at, updated_at)
			VALUES (:player_id, :name, :short_name, :birth_date, :weight, :height, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (player_id) DO NOTHING`, rows)
	})
}

// SavePlayerPhotos stores the picture URL and GUID of each player. A player that
// is not stored is skipped, and one whose GUID is already the stored one is left
// untouched.
func (p Postgres) SavePlayerPhotos(ctx context.Context, photos []football.PlayerPhoto) error {
	if len(photos) == 0 {
		return nil
	}

	ids := make([]int64, len(photos))
	guids := make([]string, len(photos))
	urls := make([]string, len(photos))

	for i, photo := range photos {
		ids[i] = int64(photo.PlayerID) //nolint:gosec // a FIFA player id is far below the int64 limit
		guids[i] = photo.PictureGUID
		urls[i] = photo.PictureURL
	}

	_, err := p.db.ExecContext(ctx, `
		UPDATE player p
		SET photo_url = v.photo_url, photo_guid = v.photo_guid, updated_at = now()
		FROM unnest($1::bigint[], $2::text[], $3::text[]) AS v(player_id, photo_guid, photo_url)
		WHERE p.player_id = v.player_id AND p.photo_guid IS DISTINCT FROM v.photo_guid`, ids, guids, urls)

	return err
}

// MissingPlayerIDs returns the ids that have no stored player, in the order
// given, without repeats.
func (p Postgres) MissingPlayerIDs(ctx context.Context, ids []uint) ([]uint, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	query, args, err := sqlx.In(`SELECT player_id FROM player WHERE player_id IN (?)`, ids)
	if err != nil {
		return nil, err
	}

	var stored []uint
	if err := p.db.SelectContext(ctx, &stored, p.db.Rebind(query), args...); err != nil {
		return nil, err
	}

	seen := make(map[uint]struct{}, len(ids))
	for _, id := range stored {
		seen[id] = struct{}{}
	}

	missing := make([]uint, 0)

	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}

		seen[id] = struct{}{}
		missing = append(missing, id)
	}

	return missing, nil
}

// GetRefereeByID returns the referee with the given ID, or an error wrapping
// apperr.ErrRecordNotFound when there is none.
func (p Postgres) GetRefereeByID(ctx context.Context, refereeID uint) (football.Referee, error) {
	var m entity.Referee
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM referee WHERE referee_id = $1`, refereeID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Referee{}, fmt.Errorf("%w: referee_id %d", apperr.ErrRecordNotFound, refereeID)
		}

		return football.Referee{}, err
	}

	return m.ToDomain(), nil
}

// SaveReferee stores the referee; a row that already exists is left untouched.
func (p Postgres) SaveReferee(ctx context.Context, referee football.Referee) error {
	m := entity.NewReferee(referee)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO referee (referee_id, association_code, name, country_code, birth_date, role, height, weight, created_at, updated_at)
		VALUES (:referee_id, :association_code, :name, :country_code, :birth_date, :role, :height, :weight, now(), now())
		ON CONFLICT (referee_id) DO NOTHING`, m)

	return err
}

// ListSeasonTeams returns the teams that played a season, or that FIFA lists as
// qualified for it, ordered by group,
// position and name, each with its line in the stored group table when it has
// one. An unknown season returns an empty slice.
func (p Postgres) ListSeasonTeams(ctx context.Context, seasonID uint) ([]football.SeasonTeam, error) {
	var teamIDs []uint
	if err := p.db.SelectContext(ctx, &teamIDs, `
		SELECT home_team_id FROM match WHERE season_id = $1 AND home_team_id > 0
		UNION
		SELECT away_team_id FROM match WHERE season_id = $1 AND away_team_id > 0
		UNION
		SELECT team_id FROM season_qualified_team WHERE season_id = $1`, seasonID); err != nil {
		return nil, err
	}

	teams, err := p.teamsByID(ctx, teamIDs)
	if err != nil {
		return nil, err
	}

	var rows []entity.Standing
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT s.* FROM standing s
		JOIN stage st ON st.stage_id = s.stage_id
		WHERE s.season_id = $1
		ORDER BY st."order" DESC`, seasonID); err != nil {
		return nil, err
	}

	standings := make(map[uint]football.Standing, len(rows))
	for _, row := range rows {
		standings[row.TeamID] = row.ToDomain()
	}

	var championRow sql.NullInt64
	if err := p.db.GetContext(ctx, &championRow,
		`SELECT champion_team_id FROM season WHERE season_id = $1`, seasonID); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	championID, hasChampion := nullID(championRow)

	result := make([]football.SeasonTeam, 0, len(teams))

	for _, team := range teams {
		standing := standings[team.TeamID]
		result = append(result, football.SeasonTeam{
			Team:         team,
			GroupID:      standing.GroupID,
			Position:     standing.Position,
			Played:       standing.Played,
			Won:          standing.Won,
			Drawn:        standing.Drawn,
			Lost:         standing.Lost,
			GoalsFor:     standing.GoalsFor,
			GoalsAgainst: standing.GoalsAgainst,
			Points:       standing.Points,
			Champion:     hasChampion && championID == team.TeamID,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		a, b := result[i], result[j]

		switch {
		case (a.GroupID == nil) != (b.GroupID == nil):
			return a.GroupID != nil
		case a.GroupID != nil && *a.GroupID != *b.GroupID:
			return *a.GroupID < *b.GroupID
		case a.Position != b.Position:
			return a.Position < b.Position
		case a.Name != b.Name:
			return a.Name < b.Name
		default:
			return a.TeamID < b.TeamID
		}
	})

	return result, nil
}

// teamsByID returns the stored teams among ids, by ID. An ID with no team is
// absent from the result.
func (p Postgres) teamsByID(ctx context.Context, ids []uint) (map[uint]football.Team, error) {
	teams := make(map[uint]football.Team, len(ids))
	if len(ids) == 0 {
		return teams, nil
	}

	query, args, err := sqlx.In(`SELECT * FROM team WHERE team_id IN (?)`, ids)
	if err != nil {
		return nil, err
	}

	var rows []entity.Team
	if err := p.db.SelectContext(ctx, &rows, p.db.Rebind(query), args...); err != nil {
		return nil, err
	}

	for _, row := range rows {
		teams[row.TeamID] = row.ToDomain()
	}

	return teams, nil
}

// playersByID returns the stored players among ids, by ID. An ID with no
// player is absent from the result.
func (p Postgres) playersByID(ctx context.Context, ids []uint) (map[uint]football.Player, error) {
	players := make(map[uint]football.Player, len(ids))
	if len(ids) == 0 {
		return players, nil
	}

	query, args, err := sqlx.In(selectPlayers+` WHERE p.player_id IN (?)`, ids)
	if err != nil {
		return nil, err
	}

	var rows []entity.PlayerListing
	if err := p.db.SelectContext(ctx, &rows, p.db.Rebind(query), args...); err != nil {
		return nil, err
	}

	for _, row := range rows {
		players[row.PlayerID] = row.ToDomain()
	}

	return players, nil
}
