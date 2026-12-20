package app

import (
	"context"
	"database/sql"
	"fmt"
	"net"

	"account/internal/config"
	"account/internal/kafka"
	_ "account/internal/migrations"
	"account/internal/repository"
	"account/internal/server"
	"account/internal/service"

	accountpb "github.com/kalnynsh/ms_contracts/account/go"
	_ "github.com/lib/pq"
	"github.com/pressly/goose"
	"github.com/pressly/goose/v3"
	"github.com/rs/zerolog"
	_ "google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/grpc"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type App struct {
	cfg    *config.Config
	logger *zerolog.Logger

	accountRepository *repository.Repository
	accountService    *service.AccountService
	accountServer     *server.Server
	grpcServer        *grpc.Server

	kafkaClient *kafka.Kafka
}

func New(logger *zerolog.Logger, cfg *config.Config) *App {
	return &App{
		cfg:    cfg,
		logger: logger,
	}
}

func (a *App) Run(ctx context.Context) error {
	accountServer, err := a.getAccountServer(ctx)

	if err != nil {
		return fmt.Errorf("failed to get account server: %w", err)
	}

	a.grpcServer = getGRPCServer(accountServer)

	listenAddress := fmt.Sprintf("%s:%d", a.cfg.Host, a.cfg.Port)

	listener, err := net.Listen("tcp", listenAddress)

	if err != nil {
		a.logger.Fatal().Err(err).Msg("failed to listen")

		return err
	}

	a.logger.Info().Msg("gRPC server start listening")

	serverErrChannel := make(chan error, 1)

	go func() {
		serverErrChannel <- a.grpcServer.Serve(listener)
	}()

	select {
	case <-ctx.Done():
		a.grpcServer.GracefulStop()

		return ctx.Err()

	case err := <-serverErrChannel:
		if err != nil {
			a.logger.Error().Err(err).Msg("failed to serve")
		}

		return err
	}
}

func (a *App) getRepository(ctx context.Context) (*repository.Repository, error) {
	if a.accountRepository == nil {
		if err := a.runMigrations(ctx); err != nil {
			return nil, fmt.Errorf("failed to run migrations: %w", err)
		}

		db, err := gorm.Open(postgres.Open(a.cfg.DbDsn), &gorm.Config{})

		if err != nil {
			return nil, fmt.Errorf("gorm failed init: %w", err)
		}

		a.accountRepository = repository.NewRepository(db, a.logger)
	}

	return a.accountRepository, nil
}

func (a *App) runMigrations(ctx context.Context) error {
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("failed to select migrations dialect: %w", err)
	}

	dbGoose, err := sql.Open("postgres", a.cfg.DbDsn)

	if err != nil {
		return fmt.Errorf("failed to create sql connection: %w", err)
	}

	if err := goose.UpContext(ctx, dbGoose, "internal/migrations"); err != nil {
		return fmt.Errorf("failed to run up migrations: %w", err)
	}

	return nil
}

func (a *App) getAccountService(ctx context.Context) (*service.AccountService, error) {
	if a.accountService == nil {
		repo, err := a.getRepository(ctx)

		if err != nil {
			return nil, fmt.Errorf("failed to get repository: %w", err)
		}

		kafkaClient, err := a.getKafkaClient(ctx)

		if err != nil {
			return nil, fmt.Errorf("failed to get kafka client: %w", err)
		}

		a.accountService = service.New(repo, kafkaClient, a.logger)

		a.kafkaClient.
			Subscribe(
				ctx,
				a.cfg.KafkaTransactionTopic,
				a.accountService.HandleTransaction,
			)

		a.logger.Info().Msg("kafka client attached to transaction service")
	}

	return a.accountService, nil
}

func (a *App) getKafkaClient(ctx context.Context) (*kafka.Kafka, error) {
	if a.kafkaClient == nil {
		producerConfig := kafka.DefaultProducerConfig(a.cfg.KafkaBrokers)
		producer := kafka.NewProducer(producerConfig, a.logger)

		kafkaClient := kafka.New(
			producer,
			a.cfg.KafkaBrokers,
			a.cfg.KafkaGroupID,
			a.logger,
		)

		a.kafkaClient = kafkaClient

		a.logger.Info().Msg("kafka client created")
	}

	return a.kafkaClient, nil
}

func (a *App) getAccountServer(ctx context.Context) (*server.Server, error) {
	if a.accountServer == nil {
		service, err := a.getAccountService(ctx)

		if err != nil {
			return nil, fmt.Errorf("failed to get service: %w", err)
		}

		a.accountServer = server.New(service, a.logger)
	}

	return a.accountServer, nil
}

func getGRPCServer(srv *server.Server) *grpc.Server {
	grpcSrv := grpc.NewServer()
	accountpb.RegisterAccountServer(grpcSrv, srv)

	return grpcSrv
}

func (a *App) Close() error {
	var errs []error

	if a.grpcServer != nil {
		a.grpcServer.GracefulStop()
	}

	if a.kafkaClient != nil {
		if err := a.kafkaClient.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close kafka client: %w", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors closing app: %w", errs)
	}

	return nil
}
