package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"account/internal/model"
	"account/internal/repository/mapper"

	"github.com/rs/zerolog"
)

type AccountService struct {
	repo   Repository
	logger *zerolog.Logger

	kafkaPublisher KafkaPublisher
}

func New(
	repo Repository,
	kafkaPublisher KafkaPublisher,
	logger *zerolog.Logger,
) *AccountService {
	return &AccountService{
		repo:           repo,
		kafkaPublisher: kafkaPublisher,
		logger:         logger,
	}
}

type TransactionRequest struct {
	RequestType string `json:"request_type"`
	UserID      uint64 `json:"user_id"`
	Amount      int64  `json:"amount"`
	OperationID uint64 `json:"operation_id"`
	RecipientID uint64 `json:"recipient_id"`
}

type TransactionResponse struct {
	RequestType string                 `json:"request_type"`
	UserID      uint64                 `json:"user_id"`
	OperationID uint64                 `json:"operation_id"`
	Result      map[string]interface{} `json:"result"`
}

type Repository interface {
	CreateUser(context.Context, model.User) (model.User, error)
	GetUser(context.Context, uint64) (model.User, error)
	GetUsers(context.Context, int, int) ([]model.User, error)
	DeleteUser(context.Context, uint64) error
	UpdateUser(context.Context, uint64, model.UpdateUser) error
	GetBalance(context.Context, uint64) (float32, error)

	UpdateBalance(
		context.Context,
		uint64,
		float32,
		model.BalanceOperationType,
	) (float32, float32, error)

	TransferBalance(context.Context, uint64, uint64, float32) error
}

type KafkaPublisher interface {
	Publish(
		ctx context.Context,
		topic string,
		key string,
		data interface{},
	) error
}

func (s *AccountService) CreateUser(
	ctx context.Context,
	newUser model.CreateUser,
) (model.User, error) {
	repoUser := mapper.CreateUserToRepoUser(newUser)
	user := mapper.RepoUserToUser(repoUser)

	return s.repo.CreateUser(ctx, user)
}

func (s *AccountService) GetUser(
	ctx context.Context,
	userID uint64,
) (model.User, error) {
	return s.repo.GetUser(ctx, userID)
}

func (s *AccountService) GetUsers(
	ctx context.Context,
	limit int,
	offset int,
) ([]model.User, error) {
	return s.repo.GetUsers(ctx, limit, offset)
}

func (s *AccountService) UpdateUser(
	ctx context.Context,
	userID uint64,
	user model.UpdateUser,
) error {
	return s.repo.UpdateUser(ctx, userID, user)
}

func (s *AccountService) DeleteUser(
	ctx context.Context,
	userID uint64,
) error {
	return s.repo.DeleteUser(ctx, userID)
}

func (s *AccountService) GetBalance(
	ctx context.Context,
	userID uint64,
) (model.GetBalanceResponse, error) {
	balance, err := s.repo.GetBalance(ctx, userID)

	if err != nil {
		s.logger.Err(err).
			Uint64("userID", userID).
			Msg("failed to get user balance")

		return model.GetBalanceResponse{}, err
	}

	return model.GetBalanceResponse{
		UserID:  userID,
		Balance: balance,
	}, nil
}

func (s *AccountService) UpdateBalance(
	ctx context.Context,
	request model.UpdateBalanceRequest,
) (model.UpdateBalanceResponse, error) {
	if request.Amount < 0 {
		return model.UpdateBalanceResponse{},
			fmt.Errorf("Amount cannot be negative")
	}

	if request.Type == model.BalanceOperationTypeCredit && request.Amount == 0 {
		return model.UpdateBalanceResponse{},
			fmt.Errorf("Amount must be positive for subtract operation")
	}

	oldBalance, newBalance, err := s.repo.UpdateBalance(ctx, request.UserID, request.Amount, request.Type)

	if err != nil {
		s.logger.Err(err).
			Uint64("userID", request.UserID).
			Float32("amount", request.Amount).
			Str("operation", string(request.Type)).
			Msg("failed to update user balance")

		return model.UpdateBalanceResponse{}, err
	}

	s.logger.Info().
		Uint64("userID", request.UserID).
		Float32("oldBalance", oldBalance).
		Float32("newBalance", newBalance).
		Float32("amount", request.Amount).
		Str("operation", string(request.Type)).
		Msg("user balance updated successfully")

	return model.UpdateBalanceResponse{
		UserID:     request.UserID,
		OldBalance: oldBalance,
		NewBalance: newBalance,
		Amount:     request.Amount,
		Operation:  request.Type,
	}, nil
}

func (s *AccountService) Deposit(
	ctx context.Context,
	userID uint64,
	amount int64,
) (model.UpdateBalanceResponse, error) {
	updateBalanceRequest := model.UpdateBalanceRequest{
		UserID: userID,
		Amount: float32(amount),
		Type:   model.BalanceOperationTypeDeposit,
	}

	response, err := s.UpdateBalance(ctx, updateBalanceRequest)

	if err != nil {
		s.logger.Err(err).
			Uint64("userID", userID).
			Int64("amount", amount).
			Msg("failed to deposit")

		return model.UpdateBalanceResponse{}, err
	}

	s.logger.Info().
		Uint64("userID", userID).
		Int64("amount", amount).
		Float32("newBalance", response.NewBalance).
		Msg("deposit operation done successful")

	return response, nil
}

func (s *AccountService) Withdraw(
	ctx context.Context,
	userID uint64,
	amount int64,
) (model.UpdateBalanceResponse, error) {
	updateBalanceRequest := model.UpdateBalanceRequest{
		UserID: userID,
		Amount: float32(amount),
		Type:   model.BalanceOperationTypeCredit,
	}

	response, err := s.UpdateBalance(ctx, updateBalanceRequest)

	if err != nil {
		s.logger.Err(err).
			Uint64("userID", userID).
			Int64("amount", amount).
			Msg("failed to withdraw")

		return model.UpdateBalanceResponse{}, err
	}

	s.logger.Info().
		Uint64("userID", userID).
		Int64("amount", amount).
		Float32("newBalance", response.NewBalance).
		Msg("withdraw operation done successful")

	return response, nil
}

func (s *AccountService) Transfer(
	ctx context.Context,
	fromUserID uint64,
	toUserID uint64,
	amount int64,
) (model.GetBalanceResponse, model.GetBalanceResponse, error) {
	if amount <= 0 {
		return model.GetBalanceResponse{},
			model.GetBalanceResponse{},
			fmt.Errorf("amount must be positive value")
	}

	if fromUserID == toUserID {
		return model.GetBalanceResponse{},
			model.GetBalanceResponse{},
			fmt.Errorf("cannot transfer to the same user")
	}

	err := s.repo.TransferBalance(
		ctx,
		fromUserID,
		toUserID,
		float32(amount),
	)

	if err != nil {
		s.logger.Err(err).
			Uint64("fromUserID", fromUserID).
			Uint64("toUserID", toUserID).
			Int64("amount", amount).
			Msg("failed to transfer balance")

		return model.GetBalanceResponse{}, model.GetBalanceResponse{}, err
	}

	s.logger.Info().
		Uint64("fromUserID", fromUserID).
		Uint64("toUserID", toUserID).
		Int64("amount", amount).
		Msg("balance transferred successfully")

	fromUserBalance, err := s.GetBalance(ctx, fromUserID)

	if err != nil {
		s.logger.Err(err).
			Uint64("userID", fromUserID).
			Msg("failed to get sender balance")

		return model.GetBalanceResponse{}, model.GetBalanceResponse{}, err
	}

	toUserBalance, err := s.GetBalance(ctx, toUserID)

	if err != nil {
		s.logger.Err(err).
			Uint64("userID", toUserID).
			Msg("failed to get recipient balance")

		return model.GetBalanceResponse{}, model.GetBalanceResponse{}, err
	}

	s.logger.Info().
		Uint64("fromUserID", fromUserID).
		Uint64("toUserID", toUserID).
		Int64("amount", amount).
		Msg("transfer was done successfully")

	return fromUserBalance, toUserBalance, nil
}

func (s *AccountService) HandleTransaction(
	ctx context.Context,
	topic string,
	key string,
	data []byte,
) error {
	s.logger.Info().
		Msg("handling transaction request")

	var transactionRequest TransactionRequest
	var err error

	if err = json.Unmarshal(data, &transactionRequest); err != nil {
		return fmt.Errorf("failed to unmarshal account response: %w", err)
	}

	transactionResponse := map[string]interface{}{
		"request_type": transactionRequest.RequestType,
		"user_id":      transactionRequest.UserID,
		"operation_id": transactionRequest.OperationID,
		"result":       false,
	}

	switch transactionRequest.RequestType {
	case "withdraw":
		_, err = s.Withdraw(ctx, transactionRequest.UserID, transactionRequest.Amount)
	case "deposit":
		_, err = s.Deposit(ctx, transactionRequest.UserID, transactionRequest.Amount)
	case "transfer":
		_, _, err = s.Transfer(
			ctx,
			transactionRequest.UserID,
			transactionRequest.RecipientID,
			transactionRequest.Amount,
		)
	default:
		err = fmt.Errorf("unknown request type: %s", transactionRequest.RequestType)
	}

	if err != nil {
		s.logger.Err(err).
			Uint64("userID", transactionRequest.UserID).
			Uint64("operationID", transactionRequest.OperationID).
			Msg("failed to handle transaction request")

		s.kafkaPublisher.Publish(
			ctx,
			"transaction_response",
			strconv.FormatUint(transactionRequest.UserID, 10),
			transactionResponse,
		)
	}

	transactionResponse["result"] = true

	s.kafkaPublisher.Publish(
		ctx,
		"transaction_response",
		strconv.FormatUint(transactionRequest.UserID, 10),
		transactionResponse,
	)

	return nil
}
