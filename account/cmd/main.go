package main

import (
	"account/internal/config"
	"account/internal/logger"
	"account/internal/repository"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// @title Account Service
// @version 1.0
// @description Account Service
// @lost localhost:8080
// @BasePath /
func main() {
	cfg, err := config.Load()

	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	logger := logger.New(cfg)
	db, err := gorm.Open(postgres.Open(cfg.DbDsn), &gorm.Config{})

	if err != nil {
		logger.Error().Msgf("Failed to connect to database: %v", err)
		return
	}

	logger.Info().Msg("database connected")

	repo := repository.NewRepository(db, &logger)
	_ = repo

	// Start gRPC-server using contracts
	listenAddress := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	netListen, err := net.Listen("tcp", listenAddress)

	if err != nil {
		logger.Error().Msgf("Failed to listen on %s: %v", listenAddress)
	}

	grpcServer := grpc.NewServer()

	// Registration health-service and reflection for debugging
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	reflection.Register(grpcServer)

	logger.Info().Msgf("gRPC server listening on %s", listenAddress)

	if err := grpcServer.Serve(netListen); err != nil {
		logger.Error().Msgf("Failed to serve gRPC: %v", err)
		return
	}

	logger.Info().Msg("service account starting up")
}
