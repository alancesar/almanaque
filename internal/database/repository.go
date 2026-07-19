package database

import (
	"context"
	"errors"
	"fifa-dataset/internal/database/model"
	"fifa-dataset/pkg/football"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type (
	Gorm struct {
		db *gorm.DB
	}
)

func NewGorm(db *gorm.DB) (*Gorm, error) {
	if err := db.AutoMigrate(
		&model.Country{},
		&model.Confederation{},
		&model.Competition{},
		&model.Season{},
		&model.Stage{},
		&model.Group{},
		&model.City{},
		&model.Stadium{},
		&model.Team{},
		&model.Player{},
		&model.SquadPlayer{},
		&model.Referee{},
		&model.Match{},
		&model.MatchEvent{},
		&model.MatchDetailsKey{},
		&model.MatchPlayer{},
		&model.MatchGoal{},
		&model.MatchBooking{},
		&model.MatchSubstitution{},
	); err != nil {
		return nil, err
	}

	return &Gorm{
		db: db,
	}, nil
}

func (g Gorm) SavePlayer(ctx context.Context, player football.Player) error {
	return gorm.G[model.Player](g.db).Create(ctx, new(model.NewPlayer(player)))
}

func (g Gorm) GetPlayerByID(ctx context.Context, playerID uint) (football.Player, error) {
	m, err := gorm.G[model.Player](g.db).Where("player_id = ?", playerID).Take(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Player{}, fmt.Errorf("%w: player_id %d", football.ErrRecordNotFound, playerID)
		}

		return football.Player{}, err
	}

	return m.ToDomain(), nil
}

func (g Gorm) SaveCity(ctx context.Context, city football.City) error {
	return gorm.G[model.City](g.db).Create(ctx, new(model.NewCity(city)))
}

func (g Gorm) SaveCompetition(ctx context.Context, competition football.Competition) error {
	return gorm.G[model.Competition](g.db).Create(ctx, new(model.NewCompetition(competition)))
}

func (g Gorm) SaveConfederation(ctx context.Context, confederation football.Confederation) error {
	return gorm.G[model.Confederation](g.db).
		Omit(clause.Associations).
		Create(ctx, new(model.NewConfederation(confederation)))
}

func (g Gorm) SaveGroup(ctx context.Context, group football.Group) error {
	return gorm.G[model.Group](g.db).
		Omit(clause.Associations).
		Create(ctx, new(model.NewGroup(group)))
}

func (g Gorm) SaveCountry(ctx context.Context, country football.Country) error {
	return gorm.G[model.Country](g.db).Create(ctx, new(model.NewCountry(country)))
}

func (g Gorm) SaveMatch(ctx context.Context, match football.Match) error {
	return gorm.G[model.Match](g.db).
		Omit(clause.Associations).
		Create(ctx, new(model.NewMatch(match)))
}

func (g Gorm) SaveMatchDetails(ctx context.Context, details football.MatchDetails) error {
	if err := g.saveMatchTeamDetails(ctx, details.MatchKey, details.HomeTeam); err != nil {
		return err
	}

	return g.saveMatchTeamDetails(ctx, details.MatchKey, details.AwayTeam)
}

func (g Gorm) saveMatchTeamDetails(ctx context.Context, mk football.MatchKey, team football.MatchTeamDetails) error {
	key := model.NewMatchDetailsKey(mk, team.TeamID)

	var players []model.MatchPlayer
	for _, p := range team.Players {
		players = append(players, model.NewMatchPlayer(key, p))
	}

	if len(players) > 0 {
		if err := g.save(ctx, &players); err != nil {
			return err
		}
	}

	var goals []model.MatchGoal
	for _, goal := range team.Goals {
		goals = append(goals, model.NewMatchGoal(key, goal))
	}

	if len(goals) > 0 {
		if err := g.save(ctx, &goals); err != nil {
			return err
		}
	}

	var bookings []model.MatchBooking
	for _, b := range team.Bookings {
		if b.PlayerID != nil {
			bookings = append(bookings, model.NewMatchBooking(key, b))
		}
	}

	if len(bookings) > 0 {
		if err := g.save(ctx, &bookings); err != nil {
			return err
		}
	}

	var substitutions []model.MatchSubstitution
	for _, s := range team.Substitutions {
		substitutions = append(substitutions, model.NewMatchSubstitution(key, s))
	}

	if len(substitutions) > 0 {
		if err := g.save(ctx, &substitutions); err != nil {
			return err
		}
	}

	return nil
}

func (g Gorm) SaveMatchTimeline(ctx context.Context, timeline football.MatchTimeline) error {
	if len(timeline.Events) == 0 {
		return nil
	}

	events := make([]model.MatchEvent, len(timeline.Events))
	for i, e := range timeline.Events {
		events[i] = model.NewMatchEvent(timeline, e)
	}

	return g.save(ctx, &events)
}

func (g Gorm) SaveReferee(ctx context.Context, referee football.Referee) error {
	return gorm.G[model.Referee](g.db).Create(ctx, new(model.NewReferee(referee)))
}

func (g Gorm) SaveStadium(ctx context.Context, stadium football.Stadium) error {
	return gorm.G[model.Stadium](g.db).
		Omit(clause.Associations).
		Create(ctx, new(model.NewStadium(stadium)))
}

func (g Gorm) SaveStage(ctx context.Context, stage football.Stage) error {
	return gorm.G[model.Stage](g.db).
		Omit(clause.Associations).
		Create(ctx, new(model.NewStage(stage)))
}

func (g Gorm) SaveTeam(ctx context.Context, team football.Team) error {
	return gorm.G[model.Team](g.db).
		Omit(clause.Associations).
		Create(ctx, new(model.NewTeam(team)))
}

func (g Gorm) SaveSeason(ctx context.Context, season football.Season) error {
	return gorm.G[model.Season](g.db).
		Omit(clause.Associations).
		Create(ctx, new(model.NewSeason(season)))
}

func (g Gorm) SaveSquadPlayer(ctx context.Context, squadPlayer football.SquadPlayer) error {
	return gorm.G[model.SquadPlayer](g.db).
		Omit(clause.Associations).
		Create(ctx, new(model.NewSquadPlayer(squadPlayer)))
}

func (g Gorm) save(ctx context.Context, m any) error {
	return g.db.WithContext(ctx).Omit(clause.Associations).Save(m).Error
}
