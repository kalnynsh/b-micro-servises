package service

import (
	"context"
	"fmt"
	"gateway/internal/mapper"
	"gateway/internal/model"

	"github.com/rs/zerolog"
)

type GatewayService struct {
	logger *zerolog.Logger

	accountService AccountService
	authService AuthService
	transactionService TransactionService
}

func New(
	accountService AccountService,
	authService AuthService,
	transactionService TransactionService,
	logger *zerolog.Logger,
) *GatewayService {
	return &GatewayService{
		accountService: accountService,
		authService: authService,
		transactionService: transactionService,
		logger: logger,
	}
} 

type AccountService interface {
	CreateUser(context.Context, model.User) (model.User, error)
	GetUser(context.Context, uint64) (model.User, error)
	GetUsers(context.Context, uint32, uint32) ([]model.User, error)
	DeleteUser(context.Context, uint64) error
	UpdateUser(context.Context, uint64, model.UpdateUser) error
}

type AuthService interface {
	Login(context.Context, string, string) (model.TokenPair, error)
	Logout(context.Context, string) error
	Register(context.Context, uint64, string, string, string) error
	Verify(ctx context.Context, accessToken string) (uint64, error)
	Refresh(ctx context.Context, refreshToken string) (model.TokenPair, error)
	DeleteUser(context.Context, uint64) error
}

type TransactionService interface {
	Deposit(context.Context, uint64, uint64) error
	Withdraw(context.Context, uint64, uint64) error
	Transfer(context.Context, uint64, uint64, uint64) error

	GetTransactions(
		context.Context, 
		uint64, 
		model.TransactionFilters,
		uint32,
		uint32,
	) ([]model.Transaction, error)
}

func (s *GatewayService) Register(
	ctx context.Context,
	newUser model.User,
	password string,
) (model.User, model.TokenPair, error) {
	user, err := s.accountService.CreateUser(ctx, newUser)

	if err != nil {
		return model.User{}, model.TokenPair{}, fmt.Errorf("failed to create user: %w", err)
	}

	if err := s.authService.Register(
		ctx,
		user.ID,
		newUser.Login,
		newUser.Email,
		password,
	); err != nil {
		return model.User{}, model.TokenPair{}, fmt.Errorf("failed to register user: %w", err)
	}

	token, err := s.authService.Login(ctx, newUser.Login, password)

	if err != nil {
		return model.User{}, model.TokenPair{}, fmt.Errorf("failed to login: %w", err)
	}

	return user, token, nil
}

func (s *GatewayService) Login(
	ctx context.Context, 
	loginOrEmail string, 
	password string,
) (model.User, model.TokenPair, error) {
	tokens, err := s.authService.Login(ctx, loginOrEmail, password)

	if err != nil {
		return model.User{}, model.TokenPair{}, fmt.Errorf("user not found: %w", err)
	}

	return model.User{}, tokens, nil
}

func (s *GatewayService) Logout(ctx context.Context, token string) error {
	if err := s.authService.Logout(ctx, token); err != nil {
		return fmt.Errorf("failed to logout: %w", err)
	}

	return nil
}

func (s *GatewayService) Refresh(
	ctx context.Context, 
	refreshToken string,
) (model.TokenPair, error) {
	return s.authService.Refresh(ctx, refreshToken)
}

func (s *GatewayService) ValidateToken(
	ctx context.Context,
	accessToken string,
) (uint64, bool, error) {
	userID, err := s.authService.Verify(ctx, accessToken)

	if err != nil {
		return 0, false, err
	}

	return userID, true, nil
}

func (s *GatewayService) CreateUser(
	ctx context.Context,
	newUser model.CreateUser,
) error {
	user := mapper.CreateUserToUser(newUser)

	_, err := s.accountService.CreateUser(ctx, user)

	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (s *GatewayService) GetUser(
	ctx context.Context,
	userID uint64,
) (model.User, error) {
	return s.accountService.GetUser(ctx, userID)
}

func (s *GatewayService) GetUsers(
	ctx context.Context,
	limit int,
	offset int,
) ([]model.User, error) {
	return s.accountService.GetUsers(ctx, uint32(limit), uint32(offset))
}

func (s *GatewayService) DeleteUser(
	ctx context.Context,
	userID uint64,
) error {
	err := s.authService.DeleteUser(ctx, userID)

	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return s.accountService.DeleteUser(ctx, userID)
}

func (s *GatewayService) UpdateUser(
	ctx context.Context,
	userID uint64,
	user model.UpdateUser,
) error {
	return s.accountService.UpdateUser(ctx, userID, user)
}

func (s *GatewayService) Deposit(
	ctx context.Context,
	userID uint64,
	amount uint64,
) error {
	return s.transactionService.Deposit(ctx, userID, amount)
}

func (s *GatewayService) Withdraw(
	ctx context.Context,
	userID uint64,
	amount uint64,
) error {
	return s.transactionService.Withdraw(ctx, userID, amount)
}

func (s *GatewayService) Transfer(
	ctx context.Context,
	fromUserID uint64,
	toUserID uint64,
	amount uint64,
) error {
	return s.transactionService.Transfer(ctx, fromUserID, toUserID, amount)
}

func (s *GatewayService) GetTransactions(
	ctx context.Context,
	userID uint64,
	filters model.TransactionFilters,
	limit int,
	offset int,
) ([]model.Transaction, error) {
	return s.transactionService.GetTransactions(ctx, userID, filters, uint32(limit), uint32(offset))
}
