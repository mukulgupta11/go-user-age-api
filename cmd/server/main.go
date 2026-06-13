package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/example/user-age-api/config"
	dbsqlc "github.com/example/user-age-api/db/sqlc"
	"github.com/example/user-age-api/internal/handler"
	applogger "github.com/example/user-age-api/internal/logger"
	"github.com/example/user-age-api/internal/repository"
	"github.com/example/user-age-api/internal/routes"
	"github.com/example/user-age-api/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "configuration error: %v\n", err)
		os.Exit(1)
	}

	logger, err := applogger.New(cfg.LogLevel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "logger error: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		_ = logger.Sync()
	}()

	if err := run(cfg, logger); err != nil {
		logger.Fatal("server stopped", zap.Error(err))
	}
}

func run(cfg config.Config, logger *zap.Logger) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}
	if err := migrate(ctx, pool); err != nil {
		return fmt.Errorf("apply database migration: %w", err)
	}

	queries := dbsqlc.New(pool)
	userRepository := repository.NewPostgresUserRepository(queries)
	userService := service.NewUserService(userRepository, logger)
	userHandler := handler.NewUserHandler(userService, logger)

	app := fiber.New(fiber.Config{
		AppName:      "User Age API",
		BodyLimit:    1024 * 1024,
		ErrorHandler: handler.ErrorHandler(logger),
	})
	routes.Register(app, userHandler, logger)

	serverErrors := make(chan error, 1)
	go func() {
		address := ":" + strconv.Itoa(cfg.Port)
		logger.Info("server listening", zap.String("address", address))
		serverErrors <- app.Listen(address)
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signals)

	select {
	case signal := <-signals:
		logger.Info("shutdown signal received", zap.String("signal", signal.String()))
	case err := <-serverErrors:
		return err
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	done := make(chan error, 1)
	go func() {
		done <- app.Shutdown()
	}()

	select {
	case err := <-done:
		return err
	case <-shutdownCtx.Done():
		return shutdownCtx.Err()
	}
}

func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	const createUsersTable = `
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			dob DATE NOT NULL
		)
	`

	_, err := pool.Exec(ctx, createUsersTable)
	return err
}
