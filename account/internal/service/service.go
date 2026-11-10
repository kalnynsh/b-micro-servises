package service

import (
	"context"
	"fmt"
	"time"

	"account/internal/model"

	"github.com/rs/zerolog"
)

type AccountService struct {
	repo   Repository
	logger *zerolog.Logger
}

func New(
	repo Repository,
	logger *zerolog.Logger,
) *AccountService {
	return &AccountService{
		repo:   repo,
		logger: logger,
	}
}

type Repository interface {
	CreateUser(context.Context, model.User) error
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

func (s *AccountService) CreateUser(
	ctx context.Context,
	newUser model.CreateUser,
) error {
	user := model.User{
		Login:      newUser.Login,
		Email:      newUser.Email,
		Phone:      newUser.Phone,
		FirstName:  newUser.FirstName,
		LastName:   newUser.LastName,
		MiddleName: newUser.MiddleName,
		Age:        newUser.Age,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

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

