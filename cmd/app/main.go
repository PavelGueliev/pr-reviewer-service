package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"pr-reviewer-service/internal/db"
	"pr-reviewer-service/internal/handlers"
	"pr-reviewer-service/internal/pullRequestService"
	"pr-reviewer-service/internal/teamService"
	"pr-reviewer-service/internal/userService"
	pullApi "pr-reviewer-service/internal/web/pullRequests"
	teamApi "pr-reviewer-service/internal/web/teams"
	userApi "pr-reviewer-service/internal/web/users"
)

func main() {
	// DB
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found:", err)
	}

	database, err := db.InitDB()
	if err != nil {
		log.Fatalf("could not connect to DB: %v", err)
	}

	// Repositories
	teamRepo := teamService.NewRepository(database)
	userRepo := userService.NewRepository(database)
	prRepo := pullRequestService.NewRepository(database)

	teamSvc := teamService.NewService(teamRepo)
	userSvc := userService.NewService(userRepo)
	prSvc := pullRequestService.NewService(prRepo, teamRepo)

	teamHandler := handlers.NewTeamHandler(teamSvc)
	userHandler := handlers.NewUserHandler(userSvc, prSvc)
	prHandler := handlers.NewPullRequestServiceHandler(prSvc)

	// Echo
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	handlers.RegisterStatsRoutes(e, prSvc)
	handlers.RegisterTeamBulkRoutes(e, prSvc)
	handlers.RegisterHealthRoutes(e, database)
	// Teams API
	strictTeams := teamApi.NewStrictHandler(teamHandler, nil)
	teamApi.RegisterHandlers(e, strictTeams)

	// Users API
	strictUsers := userApi.NewStrictHandler(userHandler, nil)
	userApi.RegisterHandlers(e, strictUsers)

	// PullRequests API
	strictPull := pullApi.NewStrictHandler(prHandler, nil)
	pullApi.RegisterHandlers(e, strictPull)

	if err := e.Start(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
