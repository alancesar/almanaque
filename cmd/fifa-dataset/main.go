package main

import (
	"context"
	"fifa-dataset/internal/database"
	"fifa-dataset/internal/database/model"
	"fifa-dataset/internal/fifa"
	"fifa-dataset/pkg/usecase"
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const (
	fifaWorldCupCompetitionID = 17
	qatar2022FinalMatchID     = 400128145
)

func main() {
	db, err := gorm.Open(sqlite.Open("fifa.db"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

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
		log.Fatal(err)
	}

	client := fifa.NewClient("https://api.fifa.com/api/v3")
	repository := database.NewGorm(db)
	backfill := usecase.NewBackfill(client, repository)

	if err := backfill.Execute(context.Background(), fifaWorldCupCompetitionID); err != nil {
		log.Fatal(err)
	}

	fetchMatchDetails := usecase.NewFetchMatchDetails(client, repository)
	if err := fetchMatchDetails.Execute(context.Background(), qatar2022FinalMatchID); err != nil {
		log.Fatal(err)
	}
}
