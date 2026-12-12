package server

import (
	"context"

	"transaction/internal/mapper"
	"transaction/internal/model"

	transactionPb "github.com/kalnynsh/ms_contracts/transaction/go"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/rs/zerolog"
)

type Server struct {
	transactionPb.UnimplementedTransactionServiceServer

	transactionService TransactionService
	logger             *zerolog.Logger
}

func New(
	transactionService TransactionService,
	logger *zerolog.Logger,
) *Server {
	return &Server{
		transactionService: transactionService,
		logger:             logger,
	}
}

type TransactionService interface {
	GetTransactionsWithDetails(
		ctx context.Context,
		params model.GetTransactionsParams,
	) ([]model.TransactionDetails, error)

	Deposit(
		ctx context.Context,
		accountID uint64,
		amount float64,
	) (model.TransactionDetails, error)

	Withdraw(
		ctx context.Context,
		accountID uint64,
		amount float64,
	) (model.TransactionDetails, error)

	Transfer(
		ctx context.Context,
		fromAccountID uint64,
		toAccountID uint64,
		amount float64,
	) (model.TransactionDetails, error)
}

func (s *Server) GetTransactions(
	ctx context.Context,
	request *transactionPb.GetTransactionsRequest,
) (*transactionPb.GetTransactionsResponse, error) {
	params := mapper.TransactionsRequestToParams(request)

	s.logger.Info().
		Interface("params", params).
		Msg("processing get transactions request")

	transactionDetails, err := s.transactionService.GetTransactionsWithDetails(ctx, params)

	if err != nil {
		s.logger.Error().Err(err).Msg("failed to get transactions")

		return nil, err
	}

	pbTransactionDetails := mapper.TransactionDetailsToPbs(transactionDetails)

	s.logger.Info().
		Int("count", len(pbTransactionDetails)).
		Msg("successfully retrieved transactions")

	return &transactionPb.GetTransactionsResponse{
		Transactions: pbTransactionDetails,
	}, nil
}

func (s *Server) Deposit(
	ctx context.Context,
	request *transactionPb.DepositRequest,
) (*emptypb.Empty, error) {
	s.logger.Info().
		Msg("processing deposit request")

	_, err := s.transactionService.Deposit(
		ctx,
		request.UserId,
		float64(request.Amount),
	)

	if err != nil {
		s.logger.Error().
			Err(err).Msg("failed to process deposit")

		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) Withdraw(
	ctx context.Context,
	request *transactionPb.WithdrawRequest,
) (*emptypb.Empty, error) {
	s.logger.Info().
		Msg("processing withdraw request")

	_, err := s.transactionService.
		Withdraw(ctx, request.UserId, float64(request.Amount))

	if err != nil {
		s.logger.Error().
			Err(err).
			Msg("failed to process withdraw")

		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) Transfer(
	ctx context.Context,
	request *transactionPb.TransferRequest,
) (*emptypb.Empty, error) {
	s.logger.Info().
		Msg("processing transfer request")

	_, err := s.transactionService.Transfer(
		ctx,
		request.UserId,
		request.Recipient,
		float64(request.Amount),
	)

	if err != nil {
		s.logger.Error().
			Err(err).
			Msg("failed to process transfer")
		
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
