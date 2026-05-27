package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	userV1 "auction.com/user-service/gen/user/v1"
	store2 "auction.com/user-service/internal/repo"
	"auction.com/user-service/internal/server"
	"github.com/caarlos0/env/v11"
	_ "github.com/lib/pq"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type Config struct {
	Mode            string `env:"MODE"             envDefault:"dev"`
	UserServicePort string `env:"USER_SERVICE_PORT" envDefault:"50052"`
	DSN             string `env:"USER_DATABASE_DSN"`
}

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(),
		5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}
	return db, nil
}

func main() {
	cfg := Config{}
	if err := env.Parse(&cfg); err != nil {
		// zerolog not yet configured — use stderr directly
		fmt.Fprintf(os.Stderr, "config parse error: %v\n", err)
		os.Exit(1)
	}

	// ── Logger setup ─────────────────────────────────────────────────────────
	zerolog.TimeFieldFormat = time.RFC3339

	if cfg.Mode != "prod" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})
	}

	logger := log.With().Str("service", "user-service").Logger()

	var (
		db  *sql.DB
		err error
	)
	for i := range 30 {
		db, err = openDB(cfg.DSN)
		if err == nil {
			break
		}
		logger.Warn().Err(err).Msgf("waiting for postgres (%d/30)", i+1)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		logger.Fatal().Err(err).Msg("postgres unavailable after 60s")
	}
	logger.Info().Msg("connected to postgres")
	store := store2.NewStore(db)
	// ── gRPC server ──────────────────────────────────────────────────────────
	grpcSrv := grpc.NewServer()
	userSrv := server.NewUserServer(store)
	userV1.RegisterUserServiceServer(grpcSrv, userSrv)

	if cfg.Mode != "prod" {
		reflection.Register(grpcSrv)
		logger.Info().Msg("gRPC reflection enabled")
	}

	addr := ":" + cfg.UserServicePort
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Fatal().Err(err).Str("addr", addr).Msg("failed to bind TCP listener")
	}

	go func() {
		logger.Info().Str("addr", addr).Str("mode", cfg.Mode).Msg("gRPC server starting")
		if err := grpcSrv.Serve(lis); err != nil {
			logger.Fatal().Err(err).Msg("gRPC server exited")
		}
	}()

	// ── Graceful shutdown ────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	logger.Info().Str("signal", sig.String()).Msg("shutdown signal received, draining connections")
	grpcSrv.GracefulStop()
	logger.Info().Msg("shutdown complete")
}
