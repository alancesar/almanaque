package database

import (
	"context"
	"errors"
	"fifa-dataset/internal/database/model"
	"fifa-dataset/pkg/football"

	"gorm.io/gorm"
)

type (
	Gorm struct {
		db *gorm.DB
	}
)

func (g Gorm) GetPlayerByID(ctx context.Context, playerID uint) (football.Player, bool, error) {
	m := model.Player{}
	if err := g.db.WithContext(ctx).First(&m, playerID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Player{}, false, nil
		}

		return football.Player{}, false, err
	}

	return m.ToDomain(), true, nil
}

func (g Gorm) SavePlayer(ctx context.Context, player football.Player) error {
	m := model.NewPlayer(player)
	if err := g.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}

	return nil
}

func (g Gorm) GetCityByID(ctx context.Context, cityID uint) (football.City, bool, error) {
	m := model.City{}
	if err := g.db.WithContext(ctx).First(&m, cityID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.City{}, false, nil
		}

		return football.City{}, false, err
	}

	return m.ToDomain(), true, nil
}

func (g Gorm) SaveCity(ctx context.Context, city football.City) error {
	m := model.NewCity(city)
	if err := g.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}

	return nil
}

func (g Gorm) GetCompetitionByID(ctx context.Context, competitionID uint) (football.Competition, bool, error) {
	m := model.Competition{}
	if err := g.db.WithContext(ctx).First(&m, competitionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Competition{}, false, nil
		}

		return football.Competition{}, false, err
	}

	return m.ToDomain(), true, nil
}

func (g Gorm) SaveCompetition(ctx context.Context, competition football.Competition) error {
	m := model.NewCompetition(competition)
	if err := g.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}

	return nil
}

func (g Gorm) GetConfederationByID(ctx context.Context, confederationID uint) (football.Confederation, bool, error) {
	m := model.Confederation{}
	if err := g.db.WithContext(ctx).First(&m, confederationID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Confederation{}, false, nil
		}

		return football.Confederation{}, false, err
	}

	return m.ToDomain(), true, nil
}

func (g Gorm) SaveConfederation(ctx context.Context, confederation football.Confederation) error {
	m := model.NewConfederation(confederation)
	if err := g.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}

	return nil
}

func (g Gorm) GetCountryByID(ctx context.Context, countryID uint) (football.Country, bool, error) {
	m := model.Country{}
	if err := g.db.WithContext(ctx).First(&m, countryID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Country{}, false, nil
		}

		return football.Country{}, false, err
	}

	return m.ToDomain(), true, nil
}

func (g Gorm) SaveCountry(ctx context.Context, country football.Country) error {
	m := model.NewCountry(country)
	if err := g.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}

	return nil
}

func (g Gorm) GetMatchByID(ctx context.Context, matchID uint) (football.Match, bool, error) {
	m := model.Match{}
	if err := g.db.WithContext(ctx).First(&m, matchID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Match{}, false, nil
		}

		return football.Match{}, false, err
	}

	return m.ToDomain(), true, nil
}

func (g Gorm) SaveMatch(ctx context.Context, match football.Match) error {
	m := model.NewMatch(match)
	if err := g.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}

	return nil
}

func (g Gorm) GetRefereeByID(ctx context.Context, refereeID uint) (football.Referee, bool, error) {
	m := model.Referee{}
	if err := g.db.WithContext(ctx).First(&m, refereeID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Referee{}, false, nil
		}

		return football.Referee{}, false, err
	}

	return m.ToDomain(), true, nil
}

func (g Gorm) SaveReferee(ctx context.Context, referee football.Referee) error {
	m := model.NewReferee(referee)
	if err := g.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}

	return nil
}

func (g Gorm) GetStadiumByID(ctx context.Context, stadiumID uint) (football.Stadium, bool, error) {
	m := model.Stadium{}
	if err := g.db.WithContext(ctx).First(&m, stadiumID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Stadium{}, false, nil
		}

		return football.Stadium{}, false, err
	}

	return m.ToDomain(), true, nil
}

func (g Gorm) SaveStadium(ctx context.Context, stadium football.Stadium) error {
	m := model.NewStadium(stadium)
	if err := g.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}

	return nil
}

func (g Gorm) GetStageByID(ctx context.Context, stageID uint) (football.Stage, bool, error) {
	m := model.Stage{}
	if err := g.db.WithContext(ctx).First(&m, stageID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Stage{}, false, nil
		}

		return football.Stage{}, false, err
	}

	return m.ToDomain(), true, nil
}

func (g Gorm) SaveStage(ctx context.Context, stage football.Stage) error {
	m := model.NewStage(stage)
	if err := g.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}

	return nil
}

func (g Gorm) GetTeamByID(ctx context.Context, teamID uint) (football.Team, bool, error) {
	m := model.Team{}
	if err := g.db.WithContext(ctx).First(&m, teamID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Team{}, false, nil
		}

		return football.Team{}, false, err
	}

	return m.ToDomain(), true, nil
}

func (g Gorm) SaveTeam(ctx context.Context, team football.Team) error {
	m := model.NewTeam(team)
	if err := g.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}

	return nil
}
