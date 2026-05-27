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

	"notification-service/internal/repo"
	"notification-service/internal/server"

	"github.com/caarlos0/env/v11"
	_ "github.com/lib/pq"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	// TODO: uncomment after running: buf generate --config config/buf.gen.notification.yaml
	// notificationV1 "notification-service/gen/notification/v1"
)

type Config struct {
	Mode string `env:"MODE"                        envDefault:"dev"`
	Port string `env:"NOTIFICATION_SERVICE_PORT"   envDefault:"50056"`
	DSN  string `env:"NOTIFICATION_DATABASE_DSN"`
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
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}
	return db, nil
}

func main() {
	cfg := Config{}
	if err := env.Parse(&cfg); err != nil {
		fmt.Fprintf(os.Stderr, "config parse error: %v\n", err)
		os.Exit(1)
	}

	zerolog.TimeFieldFormat = time.RFC3339
	if cfg.Mode != "prod" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})
	}
	logger := log.With().Str("service", "notification-service").Logger()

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

	store := repo.NewStore(db)
	grpcSrv := grpc.NewServer()

	// TODO: register after buf generate
	// notificationV1.RegisterNotificationServiceServer(grpcSrv, server.NewNotificationServer(store))
	_ = server.NewNotificationServer(store)

	if cfg.Mode != "prod" {
		reflection.Register(grpcSrv)
	}

	addr := ":" + cfg.Port
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Fatal().Err(err).Str("addr", addr).Msg("failed to bind TCP listener")
	}

	go func() {
		logger.Info().Str("addr", addr).Msg("gRPC server starting")
		if err := grpcSrv.Serve(lis); err != nil {
			logger.Fatal().Err(err).Msg("gRPC server exited")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	logger.Info().Str("signal", sig.String()).Msg("shutting down")
	grpcSrv.GracefulStop()
}
