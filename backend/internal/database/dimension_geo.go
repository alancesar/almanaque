package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"fifa-dataset/internal/database/entity"
	"fifa-dataset/pkg/football"

	"github.com/jmoiron/sqlx"
)

// GetCountryByCode returns the country with the given code, or an error
// wrapping football.ErrRecordNotFound when there is none.
func (p Postgres) GetCountryByCode(ctx context.Context, code string) (football.Country, error) {
	var m entity.Country
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM country WHERE country_code = $1`, code); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Country{}, fmt.Errorf("%w: country_code %s", football.ErrRecordNotFound, code)
		}

		return football.Country{}, err
	}

	return m.ToDomain(), nil
}

// SaveCountry stores the country; a row that already exists is left untouched.
func (p Postgres) SaveCountry(ctx context.Context, country football.Country) error {
	m := entity.NewCountry(country)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO country (country_code, name, alias, iso2_code, iso3_code, created_at, updated_at)
		VALUES (:country_code, :name, :alias, :iso2_code, :iso3_code, now(), now())
		ON CONFLICT (country_code) DO NOTHING`, m)

	return err
}

// SaveCountries stores countries in a single transaction; rows that already
// exist are left untouched.
func (p Postgres) SaveCountries(ctx context.Context, countries []football.Country) error {
	if len(countries) == 0 {
		return nil
	}

	rows := make([]entity.Country, len(countries))
	for i, c := range countries {
		rows[i] = entity.NewCountry(c)
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO country (country_code, name, alias, iso2_code, iso3_code, created_at, updated_at)
			VALUES (:country_code, :name, :alias, :iso2_code, :iso3_code, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (country_code) DO NOTHING`, rows)
	})
}

// GetConfederationByCode returns the confederation with the given code, or an
// error wrapping football.ErrRecordNotFound when there is none.
func (p Postgres) GetConfederationByCode(ctx context.Context, code string) (football.Confederation, error) {
	var m entity.Confederation
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM confederation WHERE confederation_code = $1`, code); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Confederation{}, fmt.Errorf("%w: confederation_code %s", football.ErrRecordNotFound, code)
		}

		return football.Confederation{}, err
	}

	return m.ToDomain(), nil
}

// SaveConfederation stores the confederation; a row that already exists is left
// untouched.
func (p Postgres) SaveConfederation(ctx context.Context, confederation football.Confederation) error {
	m := entity.NewConfederation(confederation)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO confederation (confederation_code, name, acronym, country_code, created_at, updated_at)
		VALUES (:confederation_code, :name, :acronym, :country_code, now(), now())
		ON CONFLICT (confederation_code) DO NOTHING`, m)

	return err
}

// SaveConfederations stores confederations in a single transaction; rows that
// already exist are left untouched.
func (p Postgres) SaveConfederations(ctx context.Context, confederations []football.Confederation) error {
	if len(confederations) == 0 {
		return nil
	}

	rows := make([]entity.Confederation, len(confederations))
	for i, c := range confederations {
		rows[i] = entity.NewConfederation(c)
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO confederation (confederation_code, name, acronym, country_code, created_at, updated_at)
			VALUES (:confederation_code, :name, :acronym, :country_code, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (confederation_code) DO NOTHING`, rows)
	})
}

// GetCityByID returns the city with the given ID, or an error wrapping
// football.ErrRecordNotFound when there is none.
func (p Postgres) GetCityByID(ctx context.Context, cityID uint) (football.City, error) {
	var m entity.City
	if err := p.db.GetContext(ctx, &m, `SELECT * FROM city WHERE city_id = $1`, cityID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.City{}, fmt.Errorf("%w: city_id %d", football.ErrRecordNotFound, cityID)
		}

		return football.City{}, err
	}

	return m.ToDomain(), nil
}

// SaveCity stores the city; a row that already exists is left untouched.
func (p Postgres) SaveCity(ctx context.Context, city football.City) error {
	m := entity.NewCity(city)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO city (city_id, name, country_code, created_at, updated_at)
		VALUES (:city_id, :name, :country_code, now(), now())
		ON CONFLICT (city_id) DO NOTHING`, m)

	return err
}

// GetStadiumByID returns the stadium with the given ID, enriched with
// stadium_metadata when present, or an error wrapping
// football.ErrRecordNotFound when there is none.
func (p Postgres) GetStadiumByID(ctx context.Context, stadiumID uint) (football.Stadium, error) {
	var m entity.Stadium
	if err := p.db.GetContext(ctx, &m, `
		SELECT s.stadium_id, s.name, s.city_id,
			sm.capacity, sm.opened_year, sm.latitude, sm.longitude, sm.photo_url,
			s.created_at, s.updated_at
		FROM stadium s
		LEFT JOIN stadium_metadata sm ON sm.stadium_id = s.stadium_id
		WHERE s.stadium_id = $1`, stadiumID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.Stadium{}, fmt.Errorf("%w: stadium_id %d", football.ErrRecordNotFound, stadiumID)
		}

		return football.Stadium{}, err
	}

	return m.ToDomain(), nil
}

// SaveStadium stores the stadium; a row that already exists is left untouched.
func (p Postgres) SaveStadium(ctx context.Context, stadium football.Stadium) error {
	m := entity.NewStadium(stadium)
	_, err := p.db.NamedExecContext(ctx, `
		INSERT INTO stadium (stadium_id, name, city_id, created_at, updated_at)
		VALUES (:stadium_id, :name, :city_id, now(), now())
		ON CONFLICT (stadium_id) DO NOTHING`, m)

	return err
}

// SaveStadiums stores stadiums in a single transaction; rows that already
// exist are left untouched.
func (p Postgres) SaveStadiums(ctx context.Context, stadiums []football.Stadium) error {
	if len(stadiums) == 0 {
		return nil
	}

	rows := make([]entity.Stadium, len(stadiums))
	for i, s := range stadiums {
		rows[i] = entity.NewStadium(s)
	}

	return p.withTx(ctx, func(tx *sqlx.Tx) error {
		return execBatch(ctx, tx, `
			INSERT INTO stadium (stadium_id, name, city_id, created_at, updated_at)
			VALUES (:stadium_id, :name, :city_id, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (stadium_id) DO NOTHING`, rows)
	})
}

// ListStadiumSummaries returns the stadiums a season played matches at, by
// name, with their curated metadata, city, country, number of matches and
// attendance. Matches without a stadium are left out. An unknown season
// returns an empty slice.
func (p Postgres) ListStadiumSummaries(ctx context.Context, seasonID uint) ([]football.StadiumSummary, error) {
	var rows []entity.StadiumSummary
	if err := p.db.SelectContext(ctx, &rows, `
		SELECT s.stadium_id, s.name, s.city_id,
			sm.capacity, sm.opened_year, sm.latitude, sm.longitude, sm.photo_url,
			c.name AS city_name, co.country_code, co.name AS country_name,
			count(*) FILTER (WHERE m.match_status = $2) AS match_count, coalesce(sum(m.attendance), 0) AS total_attendance
		FROM match m
		JOIN stadium s ON s.stadium_id = m.stadium_id
		LEFT JOIN stadium_metadata sm ON sm.stadium_id = s.stadium_id
		LEFT JOIN city c ON c.city_id = s.city_id
		LEFT JOIN country co ON co.country_code = c.country_code
		WHERE m.season_id = $1 AND m.stadium_id <> 0
		GROUP BY s.stadium_id, s.name, s.city_id,
			sm.capacity, sm.opened_year, sm.latitude, sm.longitude, sm.photo_url,
			c.name, co.country_code, co.name
		ORDER BY s.name, s.stadium_id`, seasonID, football.MatchStatusPlayed.String()); err != nil {
		return nil, err
	}

	stadiums := make([]football.StadiumSummary, len(rows))
	for i, row := range rows {
		stadiums[i] = row.ToDomain()
	}

	return stadiums, nil
}

// GetStadiumDetails returns a stadium with its curated metadata, city,
// country, and the matches and attendance it drew across every season, plus
// the seasons it hosted, oldest first. An unknown stadium returns an error
// wrapping football.ErrRecordNotFound.
func (p Postgres) GetStadiumDetails(ctx context.Context, stadiumID uint) (football.StadiumDetails, error) {
	var row entity.StadiumSummary
	if err := p.db.GetContext(ctx, &row, `
		SELECT s.stadium_id, s.name, s.city_id,
			sm.capacity, sm.opened_year, sm.latitude, sm.longitude, sm.photo_url,
			c.name AS city_name, co.country_code, co.name AS country_name,
			count(m.match_id) FILTER (WHERE m.match_status = $2) AS match_count, coalesce(sum(m.attendance), 0) AS total_attendance
		FROM stadium s
		LEFT JOIN match m ON m.stadium_id = s.stadium_id
		LEFT JOIN stadium_metadata sm ON sm.stadium_id = s.stadium_id
		LEFT JOIN city c ON c.city_id = s.city_id
		LEFT JOIN country co ON co.country_code = c.country_code
		WHERE s.stadium_id = $1
		GROUP BY s.stadium_id, s.name, s.city_id,
			sm.capacity, sm.opened_year, sm.latitude, sm.longitude, sm.photo_url,
			c.name, co.country_code, co.name`, stadiumID, football.MatchStatusPlayed.String()); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return football.StadiumDetails{}, fmt.Errorf("%w: stadium_id %d", football.ErrRecordNotFound, stadiumID)
		}

		return football.StadiumDetails{}, err
	}

	var seasonRows []entity.StadiumSeason
	if err := p.db.SelectContext(ctx, &seasonRows, `
		SELECT se.season_id, se.competition_id, se.name, se.start_date,
			count(*) FILTER (WHERE m.match_status = $2) AS match_count, coalesce(sum(m.attendance), 0) AS total_attendance
		FROM match m
		JOIN season se ON se.season_id = m.season_id
		WHERE m.stadium_id = $1
		GROUP BY se.season_id, se.competition_id, se.name, se.start_date
		ORDER BY se.start_date, se.season_id`, stadiumID, football.MatchStatusPlayed.String()); err != nil {
		return football.StadiumDetails{}, err
	}

	seasons := make([]football.StadiumSeason, len(seasonRows))
	for i, seasonRow := range seasonRows {
		seasons[i] = seasonRow.ToDomain()
	}

	return football.StadiumDetails{StadiumSummary: row.ToDomain(), Seasons: seasons}, nil
}

// ListStadiumPhotoURLs returns the source photo URL of every stadium that has
// one, by stadium ID.
func (p Postgres) ListStadiumPhotoURLs(ctx context.Context) (map[uint]string, error) {
	var rows []struct {
		StadiumID uint   `db:"stadium_id"`
		PhotoURL  string `db:"photo_url"`
	}

	if err := p.db.SelectContext(ctx, &rows, `
		SELECT stadium_id, photo_url
		FROM stadium_metadata
		WHERE photo_url IS NOT NULL AND photo_url <> ''`); err != nil {
		return nil, err
	}

	urls := make(map[uint]string, len(rows))
	for _, row := range rows {
		urls[row.StadiumID] = row.PhotoURL
	}

	return urls, nil
}

// countriesByCode returns the stored countries among codes, by code. A code
// with no country is absent from the result.
func (p Postgres) countriesByCode(ctx context.Context, codes []string) (map[string]football.Country, error) {
	countries := make(map[string]football.Country, len(codes))
	if len(codes) == 0 {
		return countries, nil
	}

	query, args, err := sqlx.In(`SELECT * FROM country WHERE country_code IN (?)`, codes)
	if err != nil {
		return nil, err
	}

	var rows []entity.Country
	if err := p.db.SelectContext(ctx, &rows, p.db.Rebind(query), args...); err != nil {
		return nil, err
	}

	for _, row := range rows {
		countries[row.CountryCode] = row.ToDomain()
	}

	return countries, nil
}

// stadiumsByID returns the stored stadiums among ids, by ID, enriched with
// stadium_metadata when present. An ID with no stadium is absent from the
// result.
func (p Postgres) stadiumsByID(ctx context.Context, ids []uint) (map[uint]football.Stadium, error) {
	stadiums := make(map[uint]football.Stadium, len(ids))
	if len(ids) == 0 {
		return stadiums, nil
	}

	query, args, err := sqlx.In(`
		SELECT s.stadium_id, s.name, s.city_id,
			sm.capacity, sm.opened_year, sm.latitude, sm.longitude, sm.photo_url,
			s.created_at, s.updated_at
		FROM stadium s
		LEFT JOIN stadium_metadata sm ON sm.stadium_id = s.stadium_id
		WHERE s.stadium_id IN (?)`, ids)
	if err != nil {
		return nil, err
	}

	var rows []entity.Stadium
	if err := p.db.SelectContext(ctx, &rows, p.db.Rebind(query), args...); err != nil {
		return nil, err
	}

	for _, row := range rows {
		stadiums[row.StadiumID] = row.ToDomain()
	}

	return stadiums, nil
}
