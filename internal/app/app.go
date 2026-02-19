package app

import (
	"context"
	"database/sql"
	"os"
	"time"

	"subscription-aggregator/internal/config"
	httpx "subscription-aggregator/internal/http"
	"subscription-aggregator/internal/http/handlers"
	"subscription-aggregator/internal/storage"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/pressly/goose/v3"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func RunServe(ctx context.Context, cfg config.Config) error {
	zerolog.TimeFieldFormat = time.RFC3339
	level, err := zerolog.ParseLevel(cfg.LogLevel)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)

	log.Logger = log.Output(os.Stdout).With().Str("service", "subscription-aggregator").Logger()

	pool, err := storage.NewPool(ctx, cfg.PostgresDSN())
	if err != nil {
		log.Error().Err(err).Msg("db pool init failed")
		return err
	}
	defer pool.Close()

	repo := storage.NewSubscriptionRepo(pool)
	h := handlers.NewSubscriptionHandler(log.Logger, repo)

	app := fiber.New(fiber.Config{
		AppName:           "subscription-aggregator",
		DisableKeepalive:  false,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
		EnablePrintRoutes: false,
	})

	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${method} ${path} ${status} - ${latency}\n",
	}))

	httpx.Register(app, h)

	addr := ":" + itoa(cfg.AppPort)
	log.Info().Str("addr", addr).Msg("http server starting")
	return app.Listen(addr)
}

func RunMigrate(ctx context.Context, cfg config.Config) error {
	zerolog.TimeFieldFormat = time.RFC3339
	level, err := zerolog.ParseLevel(cfg.LogLevel)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)

	log.Logger = log.Output(os.Stdout).With().Str("service", "subscription-aggregator").Logger()

	goose.SetDialect("postgres")

	db, err := sql.Open("pgx", cfg.PostgresURL())
	if err != nil {
		log.Error().Err(err).Msg("sql open failed")
		return err
	}
	defer db.Close()

	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	log.Info().Msg("running migrations from /migrations")
	if err := goose.UpContext(ctx, db, "/migrations"); err != nil {
		log.Error().Err(err).Msg("migrations failed")
		return err
	}

	log.Info().Msg("migrations applied")
	return nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	var b [32]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + (n % 10))
		n /= 10
	}
	return sign + string(b[i:])
}
