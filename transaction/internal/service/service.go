package service

import (
	"context"

	"transaction/internal/model"

	"github.com/rs/zerolog"
)

type TransactionService struct {
	repo           Repository
	accountService AccountService
	logger         *zerolog.Logger
}

func New(
	repo Repository,
	accountService AccountService,
	logger *zerolog.Logger,
) *TransactionService {
	return &TransactionService{
		repo:           repo,
		accountService: accountService,
		logger:         logger,
	}
}

type AccountResponse struct {
	RequestType string `json:"request_type"`
	UserID      uint64 `json:"usr_id"`
	OperationID uint64 `json:"operation_id"`
	Result      bool   `json: "result"`
}

type Repository interface {
	GetTransactions(
		context.Context,
		model.GetTransactionsParams,
	) ([]model.Transaction, error)

	GetTransactionDetails(
		context.Context,
		uint64,
	) (model.TransactionDetails, error)

	Deposit(
		context.Context,
		model.DepositParams,
	) (model.TransactionDetails, error)

	Withdraw(
		context.Context,
		model.WithdrawParams,
	) (model.TransactionDetails, error)

	Transfer(
		context.Context,
		model.TransferParams,
	) (model.TransactionDetails, error)

	UpdateTransactionStatus(
		context.Context,
		uint64,
		model.TransactionStatus,
	)
}

type AccountService interface {
	GetBalance(
		ctx context.Context,
		userID uint64,
	) (int64, error)

	Deposit(
		ctx context.Context,
		userID uint64,
		amount int64,
		operationID uint64,
	) (int64, error)

	Withdraw(
		ctx context.Context,
		userID uint64,
		amount int64,
		operationID uint64,
	) (int64, error)

	Transfer(
		ctx context.Context,
		fromAccountID uint64,
		toAccountID uint64,
		amount int64,
		operationID uint64,
	) (string, error)
}

func (s *TransactionService) GetTransactionsWithDetails(
	ctx context.Context,
	params model.GetTransactionsParams,
) ([]model.TransactionDetails, error) {
	transactions, err := s.repo.GetTransactions(ctx, params)

	if err != nil {
		s.logger.Error().Err(err).Msg("failed to get transactions")

		return nil, err
	}

	var transactionDetails []model.TransactionDetails

	for _, transaction := range transactions {
		details, err := s.repo.GetTransactionDetails(ctx, transaction.ID)

		if err != nil {
			s.logger.Error().Err(err).Uint64(
				"transaction_id",
				transaction.ID,
			).Msg("failed to get transaction details")
			continue
		}

		transactionDetails = append(transactionDetails, details)
	}

	return transactionDetails, nil
}

// TODO:
func (s *TransactionService) Deposit(
	ctx context.Context,
	userID uint64,
	amount float64,
) (model.TransactionDetails, error) {
	params := model.DepositParams{
		UserID: userID,
		Amount: amount,
	}

	result, err := s.repo.Deposit(ctx, params)

	if err != nil {
		s.logger.Error().Err(err).Uint64(
			"user_id",
			userID,
		).Msg("failed to create deposit's transaction")

		return model.TransactionDetails{}, err
	}

	return result, nil
}

func (s *TransactionService) Withdraw(
	ctx context.Context,
	accountID uint64,
	amount float64,
) (model.TransactionDetails, error) {
	params := model.WithdrawParams{
		AccountID: accountID,
		Amount: amount,
	}

	result, err := s.repo.Withdraw(ctx, params)

	if err != nil {
		s.logger.Error().Err(err).
			Uint64("account_id", accountID).
			Msg("failed to created withdraw transaction")

		return model.TransactionDetails{}, err
	}

	return result, nil
}

func (s *TransactionService) Transfer(
	ctx context.Context,
	userID uint64,
	recipient uint64,
	amount float64,
) (model.TransactionDetails, error) {
	params := model.TransferParams{
		UserID: userID,
		Recipient: recipient,
		Mount: amount,
	}

	result, err := s.repo.Transfer(ctx, params)

	if err != nil {
		s.logger.Error().
			Err(err).
			Uint64("user_id", userID).
			Uint64("recipient", recipient).
			Msg("failed to create transfer transaction")

		return model.TransactionDetails{}, err
	}

	return result, nil
}
