package database

import (
	"context"
	"fifa-dataset/internal/database/model"
	"fifa-dataset/pkg/football"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type (
	Gorm struct {
		db *gorm.DB
	}
)

func NewGorm(db *gorm.DB) *Gorm {
	return &Gorm{
		db: db,
	}
}

func (g Gorm) SavePlayer(ctx context.Context, player football.Player) error {
	return g.save(ctx, new(model.NewPlayer(player)))
}

func (g Gorm) SaveCity(ctx context.Context, city football.City) error {
	return g.save(ctx, new(model.NewCity(city)))
}

func (g Gorm) SaveCompetition(ctx context.Context, competition football.Competition) error {
	return g.save(ctx, new(model.NewCompetition(competition)))
}

func (g Gorm) SaveConfederation(ctx context.Context, confederation football.Confederation) error {
	return g.save(ctx, new(model.NewConfederation(confederation)))
}

func (g Gorm) SaveGroup(ctx context.Context, group football.Group) error {
	return g.save(ctx, new(model.NewGroup(group)))
}

func (g Gorm) SaveCountry(ctx context.Context, country football.Country) error {
	return g.save(ctx, new(model.NewCountry(country)))
}

func (g Gorm) SaveMatch(ctx context.Context, match football.Match) error {
	return g.save(ctx, new(model.NewMatch(match)))
}

func (g Gorm) GetMatchTimelineByMatchID(ctx context.Context, matchID uint) (football.MatchTimeline, error) {
	var rows []model.MatchEvent
	if err := g.db.WithContext(ctx).
		Preload("Team").
		Preload("Player").
		Preload("SecondaryTeam").
		Preload("SecondaryPlayer").
		Where("match_id = ?", matchID).
		Order("sequence").
		Find(&rows).Error; err != nil {
		return football.MatchTimeline{}, err
	}

	events := make([]football.MatchEvent, len(rows))
	for i, r := range rows {
		events[i] = r.ToDomain()
	}

	return football.MatchTimeline{
		MatchID: matchID,
		Events:  events,
	}, nil
}

func (g Gorm) SaveMatchTimeline(ctx context.Context, timeline football.MatchTimeline) error {
	if len(timeline.Events) == 0 {
		return nil
	}

	events := make([]model.MatchEvent, len(timeline.Events))
	for i, e := range timeline.Events {
		events[i] = model.NewMatchEvent(timeline.MatchID, e)
	}

	return g.save(ctx, &events)
}

func (g Gorm) SaveReferee(ctx context.Context, referee football.Referee) error {
	return g.save(ctx, new(model.NewReferee(referee)))
}

func (g Gorm) SaveStadium(ctx context.Context, stadium football.Stadium) error {
	return g.save(ctx, new(model.NewStadium(stadium)))
}

func (g Gorm) SaveStage(ctx context.Context, stage football.Stage) error {
	return g.save(ctx, new(model.NewStage(stage)))
}

func (g Gorm) SaveTeam(ctx context.Context, team football.Team) error {
	return g.save(ctx, new(model.NewTeam(team)))
}

func (g Gorm) SaveSeason(ctx context.Context, season football.Season) error {
	return g.save(ctx, new(model.NewSeason(season)))
}

func (g Gorm) SaveSquadPlayer(ctx context.Context, squadPlayer football.SquadPlayer) error {
	return g.save(ctx, new(model.NewSquadPlayer(squadPlayer)))
}

func (g Gorm) save(ctx context.Context, m any) error {
	return g.db.WithContext(ctx).Omit("created_at", clause.Associations).Save(m).Error
}
