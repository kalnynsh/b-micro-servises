package server

import (
	"account/internal/mapper"
	"account/internal/model"
	"context"

	accountpb "github.com/kalnynsh/ms_contracts/account/go"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/rs/zerolog"
)

type Server struct {
	accountpb.UnimplementedAccountServer

	accountService AccountService
	logger         *zerolog.Logger
}

func New(
	accountService AccountService,
	logger *zerolog.Logger,
) *Server {
	return &Server{
		accountService: accountService,
		logger:         logger,
	}
}

type AccountService interface {
	CreateUser(ctx context.Context, user model.CreateUser) (model.User, error)
	UpdateUser(ctx context.Context, userID uint64, user model.UpdateUser) error
	DeleteUser(ctx context.Context, userId uint64) error

	GetUser(ctx context.Context, userID uint64) (model.User, error)
	GetUsers(ctx context.Context, limit int, offset int) ([]model.User, error)

	GetBalance(ctx context.Context, userID uint64) (model.GetBalanceResponse, error)
	Deposit(ctx context.Context, userID uint64, amount int64) (model.UpdateBalanceResponse, error)
	Withdraw(ctx context.Context, userID uint64, amount int64) (model.UpdateBalanceResponse, error)
	Transfer(ctx context.Context, fromUserID uint64, toUserID uint64, amount int64) (
		model.GetBalanceResponse,
		model.GetBalanceResponse,
		error,
	)
}

func (s *Server) CreateUser(
	ctx context.Context,
	req *accountpb.CreateUserRequest,
) (*accountpb.CreateUserResponse, error) {
	newUser := mapper.PbToUserCreate(req.GetUser())

	user, err := s.accountService.CreateUser(ctx, newUser)

	if err != nil {
		return nil, err
	}

	return &accountpb.CreateUserResponse{
		User: mapper.UserToPb(user),
	}, nil
}

func (s *Server) UpdateUser(
	ctx context.Context,
	req *accountpb.UpdateUserRequest,
) (*emptypb.Empty, error) {
	user := mapper.PbToUserUpdate(req.user)

	if err := s.accountService.UpdateUser(ctx, uint64(req.GetUserId()), user); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) DeleteUser(
	ctx context.Context,
	req *accountpb.DeleteUserRequest,
) (*emptypb.Empty, error) {
	if err := s.accountService.DeleteUser(ctx, uint64(req.GetUserId())); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) GetUser(
	ctx context.Context,
	req *accountpb.GetUserRequest,
) (*accountpb.GetUserResponse, error) {
	result, err := s.accountService.GetUser(ctx, req.GetUserId())

	if err != nil {
		return nil, err
	}

	return &accountpb.GetUserResponse{
		User: mapper.UserToPb(result),
	}, nil
}

func (s *Server) GetUsers(
	ctx context.Context,
	req *accountpb.GetUsersRequest,
) (*accountpb.GetUsersResponse, error) {
	result, err := s.accountService.GetUsers(
		ctx,
		int(req.GetPagination().GetLimit()),
		int(req.GetPagination().GetOffset()),
	)

	if err != nil {
		return nil, err
	}

	return &accountpb.GetUsersResponse{
		Users: mapper.UsersToPbs(result),
	}, nil
}

func (s *Server) GetBalance(
	ctx context.Context,
	request *accountpb.GetBalanceRequest,
) (*accountpb.GetBalanceResponse, error) {
	response, err := s.accountService.GetBalance(ctx, request.GetUserId())

	if err != nil {
		return &accountpb.GetBalanceResponse{
			Balance: 0,
		}, err
	}

	return &accountpb.GetBalanceResponse{
		Balance: int64(response.Balance),
	}, nil
}

func (s *Server) Deposit(
	ctx context.Context,
	request *accountpb.DepositRequest,
) (*accountpb.DepositResponse, error) {
	response, err := s.accountService.Deposit(
		ctx,
		request.GetUserId(),
		request.GetAmount(),
	)

	if err != nil {
		return &accountpb.DepositResponse{
			Status:  "failed",
			Balance: 0,
		}, err
	}

	return &accountpb.DepositResponse{
		Status:  "completed",
		Balance: int64(response.NewBalance),
	}, nil
}

func (s *Server) Withdraw(
	ctx context.Context,
	request *accountpb.WithdrawRequest,
) (*accountpb.WithdrawResponse, error) {
	response, err := s.accountService.Withdraw(
		ctx,
		request.GetUserId(),
		request.GetAmount(),
	)

	if err != nil {
		return &accountpb.WithdrawResponse{
			Status:  "failed",
			Balance: 0,
		}, err
	}

	return &accountpb.WithdrawResponse{
		Status:  "completed",
		Balance: int64(response.NewBalance),
	}, nil
}

func (s *Server) Transfer(
	ctx context.Context,
	request *accountpb.TransferRequest,
) (*accountpb.TransferResponse, error) {
	fromUserBalance, toUserBalance, err := s.accountService.Transfer(
		ctx,
		request.GetUserId(),
		request.GetRecipientId(),
		request.GetAmount(),
	)

	if err != nil {
		return &accountpb.TransferResponse{
			Status:           "failed",
			UserBalance:      0,
			RecipientBalance: 0,
		}, err
	}

	return &accountpb.TransferResponse{
		Status:           "completed",
		UserBalance:      int64(fromUserBalance.Balance),
		RecipientBalance: int64(toUserBalance.Balance),
	}, nil
}
