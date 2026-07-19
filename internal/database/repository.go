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
		&model.MatchPlayer{},
		&model.MatchGoal{},
		&model.MatchBooking{},
		&model.MatchSubstitution{},
		&model.FailedEvent{},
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
	if m, err := gorm.G[model.Player](g.db).Where("player_id = ?", playerID).Take(ctx); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Player{}, fmt.Errorf("%w: player_id %d", football.ErrRecordNotFound, playerID)
		}

		return football.Player{}, err
	} else {
		return m.ToDomain(), nil
	}
}

func (g Gorm) GetCompetitionByID(ctx context.Context, competitionID uint) (football.Competition, error) {
	if m, err := gorm.G[model.Competition](g.db).Where("competition_id = ?", competitionID).Take(ctx); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Competition{}, fmt.Errorf("%w: competition_id %d", football.ErrRecordNotFound, competitionID)
		}

		return football.Competition{}, err
	} else {
		return m.ToDomain(), nil
	}
}

func (g Gorm) GetConfederationByCode(ctx context.Context, code string) (football.Confederation, error) {
	if m, err := gorm.G[model.Confederation](g.db).Where("confederation_code = ?", code).Take(ctx); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Confederation{}, fmt.Errorf("%w: confederation_code %s", football.ErrRecordNotFound, code)
		}

		return football.Confederation{}, err
	} else {
		return m.ToDomain(), nil
	}
}

func (g Gorm) GetGroupByID(ctx context.Context, groupID uint) (football.Group, error) {
	if m, err := gorm.G[model.Group](g.db).Where("group_id = ?", groupID).Take(ctx); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Group{}, fmt.Errorf("%w: group_id %d", football.ErrRecordNotFound, groupID)
		}

		return football.Group{}, err
	} else {
		return m.ToDomain(), nil
	}
}

func (g Gorm) GetCountryByCode(ctx context.Context, code string) (football.Country, error) {
	if m, err := gorm.G[model.Country](g.db).Where("country_code = ?", code).Take(ctx); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Country{}, fmt.Errorf("%w: country_code %s", football.ErrRecordNotFound, code)
		}

		return football.Country{}, err
	} else {
		return m.ToDomain(), nil
	}
}

func (g Gorm) GetMatchByID(ctx context.Context, matchID uint) (football.Match, error) {
	if m, err := gorm.G[model.Match](g.db).Where("match_id = ?", matchID).Take(ctx); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Match{}, fmt.Errorf("%w: match_id %d", football.ErrRecordNotFound, matchID)
		}

		return football.Match{}, err
	} else {
		return m.ToDomain(), nil
	}
}

func (g Gorm) GetRefereeByID(ctx context.Context, refereeID uint) (football.Referee, error) {
	if m, err := gorm.G[model.Referee](g.db).Where("referee_id = ?", refereeID).Take(ctx); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Referee{}, fmt.Errorf("%w: referee_id %d", football.ErrRecordNotFound, refereeID)
		}

		return football.Referee{}, err
	} else {
		return m.ToDomain(), nil
	}
}

func (g Gorm) GetStadiumByID(ctx context.Context, stadiumID uint) (football.Stadium, error) {
	if m, err := gorm.G[model.Stadium](g.db).Where("stadium_id = ?", stadiumID).Take(ctx); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Stadium{}, fmt.Errorf("%w: stadium_id %d", football.ErrRecordNotFound, stadiumID)
		}

		return football.Stadium{}, err
	} else {
		return m.ToDomain(), nil
	}
}

func (g Gorm) GetStageByID(ctx context.Context, stageID uint) (football.Stage, error) {
	if m, err := gorm.G[model.Stage](g.db).Where("stage_id = ?", stageID).Take(ctx); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Stage{}, fmt.Errorf("%w: stage_id %d", football.ErrRecordNotFound, stageID)
		}

		return football.Stage{}, err
	} else {
		return m.ToDomain(), nil
	}
}

func (g Gorm) GetTeamByID(ctx context.Context, teamID uint) (football.Team, error) {
	if m, err := gorm.G[model.Team](g.db).Where("team_id = ?", teamID).Take(ctx); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Team{}, fmt.Errorf("%w: team_id %d", football.ErrRecordNotFound, teamID)
		}

		return football.Team{}, err
	} else {
		return m.ToDomain(), nil
	}
}

func (g Gorm) GetSeasonByID(ctx context.Context, seasonID uint) (football.Season, error) {
	if m, err := gorm.G[model.Season](g.db).Where("season_id = ?", seasonID).Take(ctx); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.Season{}, fmt.Errorf("%w: season_id %d", football.ErrRecordNotFound, seasonID)
		}

		return football.Season{}, err
	} else {
		return m.ToDomain(), nil
	}
}

func (g Gorm) GetSquadPlayer(ctx context.Context, teamID, playerID, seasonID uint) (football.SquadPlayer, error) {
	if m, err := gorm.G[model.SquadPlayer](g.db).
		Where("team_id = ? AND player_id = ? AND season_id = ?", teamID, playerID, seasonID).
		Take(ctx); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.SquadPlayer{}, fmt.Errorf("%w: squad_player team_id %d player_id %d season_id %d", football.ErrRecordNotFound, teamID, playerID, seasonID)
		}

		return football.SquadPlayer{}, err
	} else {
		return m.ToDomain(), nil
	}
}

func (g Gorm) GetSquadByTeamAndSeasonID(ctx context.Context, teamID, seasonID uint) (football.Squad, error) {
	players, err := gorm.G[[]model.SquadPlayer](g.db).
		Where("team_id = ? AND season_id = ?", teamID, seasonID).
		Find(ctx)
	if err != nil {
		return football.Squad{}, err
	}

	if len(players) == 0 {
		return football.Squad{}, fmt.Errorf("%w: team_id %d season_id %d", football.ErrRecordNotFound, teamID, seasonID)
	}

	// TODO fix me
	return football.Squad{
		CompetitionID: 0,
		SeasonID:      0,
		TeamID:        0,
		Players:       nil,
	}, err
}

func (g Gorm) GetMatchDetails(ctx context.Context, matchID uint) (football.MatchDetails, error) {
	match, err := g.GetMatchByID(ctx, matchID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return football.MatchDetails{}, fmt.Errorf("%w: match_id %d", football.ErrRecordNotFound, matchID)
		}

		return football.MatchDetails{}, err
	}

	var players []model.MatchPlayer
	if err := g.db.Where("match_id = ?", matchID).Order("sequence").Find(&players).Error; err != nil {
		return football.MatchDetails{}, err
	}

	if len(players) == 0 {
		return football.MatchDetails{}, fmt.Errorf("%w: match_id %d", football.ErrRecordNotFound, matchID)
	}

	var bookings []model.MatchBooking
	if err := g.db.Where("match_id = ?", matchID).Order("sequence").Find(&bookings).Error; err != nil {
		return football.MatchDetails{}, err
	}

	var goals []model.MatchGoal
	if err := g.db.Where("match_id = ?", matchID).Order("sequence").Find(&goals).Error; err != nil {
		return football.MatchDetails{}, err
	}

	var substitutions []model.MatchSubstitution
	if err := g.db.Where("match_id = ?", matchID).Order("sequence").Find(&substitutions).Error; err != nil {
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
		HomeTeam: model.InitMatchTeamDetails(match.HomeTeam),
		AwayTeam: model.InitMatchTeamDetails(match.AwayTeam),
	}

	appendPlayersInMatchTeamDetails(players, &details)
	appendBookingsInMatchTeamDetails(bookings, &details)
	appendGoalsInMatchTeamDetails(goals, &details)
	appendSubstitutionsInMatchTeamDetails(substitutions, &details)

	return details, nil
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

func (g Gorm) SaveFailedEvent(ctx context.Context, eventID, eventType, payload, reason string) error {
	return gorm.G[model.FailedEvent](g.db).Create(ctx, &model.FailedEvent{
		EventID:   eventID,
		EventType: eventType,
		Payload:   payload,
		Reason:    reason,
	})
}

func (g Gorm) save(ctx context.Context, m any) error {
	return g.db.WithContext(ctx).Omit(clause.Associations).Save(m).Error
}

func appendPlayersInMatchTeamDetails(players []model.MatchPlayer, details *football.MatchDetails) {
	for _, player := range players {
		if player.TeamID == details.HomeTeam.TeamID {
			details.HomeTeam.Players = append(details.HomeTeam.Players, player.ToDomain())
		}

		if player.TeamID == details.AwayTeam.TeamID {
			details.AwayTeam.Players = append(details.AwayTeam.Players, player.ToDomain())
		}
	}
}

func appendBookingsInMatchTeamDetails(bookings []model.MatchBooking, details *football.MatchDetails) {
	for _, booking := range bookings {
		if booking.TeamID == details.HomeTeam.TeamID {
			details.HomeTeam.Bookings = append(details.HomeTeam.Bookings, booking.ToDomain())
		}

		if booking.TeamID == details.AwayTeam.TeamID {
			details.AwayTeam.Bookings = append(details.AwayTeam.Bookings, booking.ToDomain())
		}
	}
}

func appendGoalsInMatchTeamDetails(goals []model.MatchGoal, details *football.MatchDetails) {
	for _, goal := range goals {
		if goal.PlayerTeamID == details.HomeTeam.TeamID {
			details.HomeTeam.Goals = append(details.HomeTeam.Goals, goal.ToDomain())
		}

		if goal.PlayerTeamID == details.AwayTeam.TeamID {
			details.AwayTeam.Goals = append(details.AwayTeam.Goals, goal.ToDomain())
		}
	}
}

func appendSubstitutionsInMatchTeamDetails(substitutions []model.MatchSubstitution, details *football.MatchDetails) {
	for _, substitution := range substitutions {
		if substitution.TeamID == details.HomeTeam.TeamID {
			details.HomeTeam.Substitutions = append(details.HomeTeam.Substitutions, substitution.ToDomain())
		}

		if substitution.TeamID == details.AwayTeam.TeamID {
			details.AwayTeam.Substitutions = append(details.AwayTeam.Substitutions, substitution.ToDomain())
		}
	}
}
