package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/tarun-pratap-singh-123/myapi/config"
	"github.com/tarun-pratap-singh-123/myapi/internal/handlers"
	"github.com/tarun-pratap-singh-123/myapi/internal/middleware"
	"github.com/tarun-pratap-singh-123/myapi/internal/models"
	"github.com/tarun-pratap-singh-123/myapi/internal/repository"
	"github.com/tarun-pratap-singh-123/myapi/internal/routes"
	"github.com/tarun-pratap-singh-123/myapi/internal/services"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// ── 1. Load config ────────────────────────────────────────────────────────
	// Reads .env file (dev) or environment variables (production).
	cfg := config.Load()

	// ── 2. Set up structured logger ───────────────────────────────────────────
	// In development: pretty colored output (ConsoleWriter).
	// In production: JSON output — easy to parse by log aggregators.
	if cfg.IsDevelopment() {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Info().Str("env", cfg.Env).Str("port", cfg.Port).Msg("starting server")

	// ── 3. Connect to PostgreSQL ───────────────────────────────────────────────
	// GORM's gorm.Config lets you tune the ORM behavior.
	gormConfig := &gorm.Config{
		// In production, set to logger.Silent to avoid leaking SQL in logs.
		// In development, logger.Inithub.com/rs/zerologfo prints every query — useful for debugging.
		Logger: logger.Default.LogMode(logger.Info),
	}
	if !cfg.IsDevelopment() {
		gormConfig.Logger = logger.Default.LogMode(logger.Silent)
	}

	db, err := gorm.Open(postgres.Open(cfg.DSN()), gormConfig)
	if err != nil {
		// log.Fatal logs the error then calls os.Exit(1).
		// We exit immediately — the app is useless without a DB connection.
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	log.Info().Msg("connected to PostgreSQL")

	// ── 4. Configure the connection pool ──────────────────────────────────────
	// GORM wraps database/sql. Get the underlying *sql.DB to configure pooling.
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to get sql.DB")
	}
	// Maximum open connections to the DB at any time.
	// Too few = requests queue up. Too many = DB gets overwhelmed.
	sqlDB.SetMaxOpenConns(25)
	// Maximum idle connections kept in the pool when there's no traffic.
	sqlDB.SetMaxIdleConns(10)
	// How long a connection can sit idle before being closed.
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	// ── 5. Run DB migrations ───────────────────────────────────────────────────
	// AutoMigrate creates or updates tables to match the struct definition.
	// In production, consider using a migration tool like golang-migrate instead,
	// for more control over schema changes.
	if err := db.AutoMigrate(&models.User{}); err != nil {
		log.Fatal().Err(err).Msg("failed to run migrations")
	}
	log.Info().Msg("database migrations complete")

	// ── 6. Wire up dependencies (dependency injection by hand) ────────────────
	// This is the composition root — where you connect all the layers together.
	// Order: Repository → Service → Handler
	// Each layer depends only on the interface of the layer below it.
	userRepo := repository.NewUserRepository(db)
	userService := services.NewUserService(userRepo, cfg.JWTSecret, cfg.JWTExpiryHours)
	userHandler := handlers.NewUserHandler(userService)

	// ── 7. Create Gin router ──────────────────────────────────────────────────
	// gin.SetMode before gin.New() affects debug output.
	if !cfg.IsDevelopment() {
		gin.SetMode(gin.ReleaseMode)
	}

	// gin.New() = no middleware. We add our own below.
	// (gin.Default() would add its own logger which we don't want — we use zerolog)
	r := gin.New()

	// Recovery catches panics and returns 500 instead of crashing the server.
	// Always include this.
	r.Use(gin.Recovery())

	// Our structured zerolog request logger.
	r.Use(middleware.Logger())

	// ── 8. Register all routes ────────────────────────────────────────────────
	routes.Setup(r, userHandler, cfg.JWTSecret)

	// ── 9. Start server with graceful shutdown ────────────────────────────────
	// We run the server in a goroutine so it doesn't block,
	// then wait for a shutdown signal (Ctrl+C or SIGTERM from Docker/K8s).
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
		// Timeouts prevent slow clients from holding connections open forever.
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start the server in a background goroutine.
	go func() {
		log.Info().Str("addr", srv.Addr).Msg("server listening")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server error")
		}
	}()

	// Block here until we receive SIGINT (Ctrl+C) or SIGTERM (Docker stop).
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit // wait for signal

	log.Info().Msg("shutting down server...")

	// Give in-flight requests up to 30 seconds to finish.
	// After that, force shutdown.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal().Err(err).Msg("forced shutdown")
	}

	// Close the DB connection pool cleanly.
	if err := sqlDB.Close(); err != nil {
		log.Error().Err(err).Msg("error closing database")
	}

	log.Info().Msg("server stopped")
}
