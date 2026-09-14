package app

import (
	"context"
	"fmt"
	"net"

	"gateway/internal/account"
	"gateway/internal/auth"
	"gateway/internal/config"
	"gateway/internal/interceptor"
	"gateway/internal/server"
	"gateway/internal/service"
	"gateway/internal/transaction"

	accountpb "github.com/kalnynsh/ms_contracts/account/go"
	authpb "github.com/kalnynsh/ms_contracts/auth/go"
	gatewaypb "github.com/kalnynsh/ms_contracts/gateway/go"
	transactionpb "github.com/kalnynsh/ms_contracts/transaction/go"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	_ "google.golang.org/genproto/googleapis/api/annotations"
	_ "github.com/lib/pq"
)

type App struct {
	cfg    *config.Config
	logger *zerolog.Logger

	service            *service.GatewayService
	authService        *auth.Service
	accountService     *account.Service
	transactionService *transaction.Service

	server     *server.Server
	grpcServer *grpc.Server
}

func New(logger *zerolog.Logger, cfg *config.Config) *App {
	return &App{
		cfg:    cfg,
		logger: logger,
	}
}

func (a *App) Run(ctx context.Context) error {
	gatewayServer, err := a.getGatewayServer(ctx)

	if err != nil {
		return fmt.Errorf("failed to get gateway server: %w", err)
	}

	a.grpcServer = a.getGRPCServer(gatewayServer)

	listenAddress := fmt.Sprintf("%s:%d", a.cfg.Host, a.cfg.Port)
	listen, err := net.Listen("tcp", listenAddress)

	if err != nil {
		a.logger.Fatal().Err(err).Msg("failed to listen")

		return err
	}

	a.logger.Info().Msg("gRPC server listen")
	serverErrorChannel := make(chan error, 1)

	go func() {
		serverErrorChannel <- a.grpcServer.Serve(listen)
	}()

	select {

	case <-ctx.Done():
		a.grpcServer.GracefulStop()
		return ctx.Err()

	case err := <-serverErrorChannel:
		if err != nil {
			a.logger.Error().Err(err).Msg("failed to serve")
		}
		return err
	}
}

func (a *App) Close() error {
	if a.grpcServer != nil {
		a.grpcServer.GracefulStop()
	}

	return nil
}

func (a *App) getGatewayServer(ctx context.Context) (*server.Server, error) {
	if a.server == nil {
		service, err := a.getGatewayService(ctx)

		if err != nil {
			return nil, fmt.Errorf("failed to get service: %w", err)
		}

		a.server = server.New(service, a.logger)
	}

	return a.server, nil
}

func (a *App) getGatewayService(ctx context.Context) (*service.GatewayService, error) {
	if a.service == nil {
		authService, err := a.getAuthService(ctx)

		if err != nil {
			return nil, fmt.Errorf("failed to get auth service: %w", err)
		}

		accountService, err := a.getAccountService(ctx)

		if err != nil {
			return nil, fmt.Errorf("failed to get account service: %w", err)
		}

		transactionService, err := a.getTransactionService(ctx)

		if err != nil {
			return nil, fmt.Errorf("failed to get transaction service: %w", err)
		}

		a.service = service.New(
			accountService,
			authService,
			transactionService,
			a.logger,
		)
	}

	return a.service, nil
}

func (a *App) getAuthService(ctx context.Context) (*auth.Service, error) {
	if a.authService == nil {
		connection, err := grpc.NewClient(
			a.cfg.AuthGrpcHost,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)

		if err != nil {
			return nil, fmt.Errorf("failed to create auth service: %w", err)
		}

		client := authpb.NewAuthClient(connection)
		a.authService = auth.NewService(client)
	}

	return a.authService, nil
}

func (a *App) getAccountService(ctx context.Context) (*account.Service, error) {
	if a.accountService == nil {
		connection, err := grpc.NewClient(
			a.cfg.AccountGrpcHost,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)

		if err != nil {
			return nil, fmt.Errorf("failed to create account service: %w", err)
		}

		client := accountpb.NewAccountClient(connection)
		a.accountService = account.New(client)
	}

	return a.accountService, nil
}

func (a *App) getTransactionService(ctx context.Context) (*transaction.Service, error) {
	if a.transactionService == nil {
		connection, err := grpc.NewClient(
			a.cfg.TransactionGrpcHost,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)

		if err != nil {
			return nil, fmt.Errorf("failed to create transaction service: %w", err)
		}

		client := transactionpb.NewTransactionService(connection)
		a.transactionService = transaction.New(client)
	}

	return a.transactionService, nil
}

func (a *App) getGRPCServer(srv *server.Server) *grpc.Server {
	jwtInterceptor := interceptor.NewJWTInterceptor(a.cfg.JwtSecret)

	grpcSrv := grpc.NewServer(
		grpc.UnaryInterceptor(jwtInterceptor.UnaryInterceptor()),
	)

	gatewaypb.RegisterGatewayServer(grpcSrv, srv)

	return grpcSrv
}
