package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// MatchEvent is the database row of the match event table.
	MatchEvent struct {
		EventID           uint      `db:"event_id"`
		MatchID           uint      `db:"match_id"`
		CompetitionID     uint      `db:"competition_id"`
		SeasonID          uint      `db:"season_id"`
		StageID           uint      `db:"stage_id"`
		GroupID           *uint     `db:"group_id"`
		Order             uint      `db:"sequence"`
		TeamID            *uint     `db:"team_id"`
		PlayerID          *uint     `db:"player_id"`
		SecondaryTeamID   *uint     `db:"secondary_team_id"`
		SecondaryPlayerID *uint     `db:"secondary_player_id"`
		Timestamp         time.Time `db:"timestamp"`
		Minute            string    `db:"minute"`
		Period            string    `db:"period"`
		Type              string    `db:"type"`
		ScoreHome         uint      `db:"score_home"`
		ScoreAway         uint      `db:"score_away"`
		PenaltyScoreHome  uint      `db:"penalty_score_home"`
		PenaltyScoreAway  uint      `db:"penalty_score_away"`
		Description       *string   `db:"description"`
		PositionX         *float64  `db:"position_x"`
		PositionY         *float64  `db:"position_y"`
		GoalPositionY     *float64  `db:"goal_position_y"`
		GoalPositionZ     *float64  `db:"goal_position_z"`
		CreatedAt         time.Time `db:"created_at"`
		UpdatedAt         time.Time `db:"updated_at"`
	}
)

// NewMatchEvent maps the domain match event to its database row.
func NewMatchEvent(timeline football.MatchTimeline, e football.MatchEvent) MatchEvent {
	db := MatchEvent{
		EventID:          e.EventID,
		MatchID:          timeline.MatchID,
		CompetitionID:    timeline.CompetitionID,
		SeasonID:         timeline.SeasonID,
		StageID:          timeline.StageID,
		GroupID:          timeline.GroupID,
		Order:            e.Order,
		Timestamp:        e.Timestamp,
		Minute:           e.Minute,
		Period:           e.Period.String(),
		Type:             e.Type.String(),
		ScoreHome:        e.Score.Home,
		ScoreAway:        e.Score.Away,
		PenaltyScoreHome: e.PenaltyScore.Home,
		PenaltyScoreAway: e.PenaltyScore.Away,
		Description:      e.Description,
	}

	if e.Team != nil {
		db.TeamID = &e.Team.TeamID
	}

	if e.Player != nil {
		db.PlayerID = &e.Player.PlayerID
	}

	if e.SecondaryTeam != nil {
		db.SecondaryTeamID = &e.SecondaryTeam.TeamID
	}

	if e.SecondaryPlayer != nil {
		db.SecondaryPlayerID = &e.SecondaryPlayer.PlayerID
	}

	if e.Position != nil {
		db.PositionX = &e.Position.X
		db.PositionY = &e.Position.Y
	}

	if e.GoalPosition != nil {
		db.GoalPositionY = &e.GoalPosition.Y
		db.GoalPositionZ = &e.GoalPosition.Z
	}

	return db
}

// TableName returns the name of the table the row is stored in.
func (e MatchEvent) TableName() string {
	return "match_timeline"
}

// ToDomain maps the database row back to its domain entity.
func (e MatchEvent) ToDomain() football.MatchEvent {
	d := football.MatchEvent{
		EventID:   e.EventID,
		Order:     e.Order,
		Timestamp: e.Timestamp,
		Minute:    e.Minute,
		Period:    football.ParseMatchPeriod(e.Period),
		Type:      football.ParseEventType(e.Type),
		Score: football.Score{
			Home: e.ScoreHome,
			Away: e.ScoreAway,
		},
		PenaltyScore: football.Score{
			Home: e.PenaltyScoreHome,
			Away: e.PenaltyScoreAway,
		},
		Description: e.Description,
	}

	if e.TeamID != nil {
		d.Team = &football.Team{TeamID: *e.TeamID}
	}

	if e.PlayerID != nil {
		d.Player = &football.Player{PlayerID: *e.PlayerID}
	}

	if e.SecondaryTeamID != nil {
		d.SecondaryTeam = &football.Team{TeamID: *e.SecondaryTeamID}
	}

	if e.SecondaryPlayerID != nil {
		d.SecondaryPlayer = &football.Player{PlayerID: *e.SecondaryPlayerID}
	}

	if e.PositionX != nil && e.PositionY != nil {
		d.Position = &football.PitchPosition{
			X: *e.PositionX,
			Y: *e.PositionY,
		}
	}

	if e.GoalPositionY != nil && e.GoalPositionZ != nil {
		d.GoalPosition = &football.GoalPosition{
			Y: *e.GoalPositionY,
			Z: *e.GoalPositionZ,
		}
	}

	return d
}
