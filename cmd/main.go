package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"test_DN/config"
	"test_DN/internal/handler"
	"test_DN/internal/middleware"
	"test_DN/internal/repository"
	"test_DN/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

func main() {
	cfg := config.LoadConfig()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.Background()

	dbpool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("pgxpool.New failed", "err", err)
		log.Fatal(err)
	}
	defer dbpool.Close()

	userRepo := &repository.UserRepository{DB: dbpool, Logger: logger}
	taskRepo := &repository.TaskRepository{DB: dbpool, Logger: logger}
	userService := &service.UserService{UserRepo: userRepo, TaskRepo: taskRepo}
	userHandler := &handler.UserHandler{Service: userService}

	e := echo.New()
	e.Use(middleware.JWTMiddleware(cfg.JWTSecret))

	e.GET("/users/:id/status", userHandler.GetStatus)
	e.GET("/users/leaderboard", userHandler.GetLeaderboard)
	e.POST("/users/:id/task/complete", userHandler.CompleteTask)
	e.POST("/users/:id/referrer", userHandler.AddReferrer)

	logger.Info("Starting server...", "port", cfg.ServerPort)
	log.Fatal(e.Start(":" + cfg.ServerPort))
}
