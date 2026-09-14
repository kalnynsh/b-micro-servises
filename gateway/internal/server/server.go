package server

import (
	"context"

	"gateway/internal/interceptor"
	"gateway/internal/mapper"
	"gateway/internal/model"

	gatewayPb "github.com/kalnynsh/ms_contracts/gateway/go"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/rs/zerolog"
)

type Server struct {
	gatewayPb.UnimplementedGatewayServer

	gatewayService GatewayService
	logger         *zerolog.Logger
}

func New(
	gatewayService GatewayService,
	logger *zerolog.Logger,
) *Server {
	return &Server{
		gatewayService: gatewayService,
		logger:         logger,
	}
}

type GatewayService interface {
	Register(context.Context, model.User, string) (model.User, model.TokenPair, error)
	Login(context.Context, string, string) (model.User, model.TokenPair, error)
	Logout(context.Context, string) error

	Refresh(context.Context, string) (model.TokenPair, error)
	ValidateToken(context.Context, string) (uint64, bool, error)

	CreateUser(context.Context, model.CreateUser) error
	UpdateUser(context.Context, uint64, model.UpdateUser) error
	DeleteUser(context.Context, uint64) error

	GetUser(ctx context.Context, userID uint64) (model.User, error)
	GetUsers(ctx context.Context, limit int, offset int) ([]model.User, error)

	Deposit(ctx context.Context, userID uint64, amount uint64) error
	Withdraw(ctx context.Context, userID uint64, amount uint64) error
	Transfer(ctx context.Context, fromUserID uint64, toUserID uint64, amount uint64) error

	GetTransactions(
		ctx context.Context,
		userID uint64,
		filters model.TransactionFilters,
		limit int,
		offset int,
	) ([]model.Transaction, error)
}

func (s *Server) Register(
	ctx context.Context,
	request *gatewayPb.RegisterRequest,
) (*gatewayPb.RegisterResponse, error) {
	user := mapper.PbToUser(request.GetUser())

	createdUser, tokens, err := s.gatewayService.Register(ctx, user, request.Password)

	if err != nil {
		return nil, err
	}

	return &gatewayPb.RegisterResponse{
		User:   mapper.UserToPb(createdUser),
		Tokens: mapper.TokenPairToPb(tokens),
	}, nil
}

func (s *Server) Login(
	ctx context.Context,
	request *gatewayPb.LoginRequest,
) (*gatewayPb.LoginResponse, error) {
	user, tokens, err := s.gatewayService.Login(
		ctx,
		request.GetLoginOrEmail(),
		request.GetPassword(),
	)

	if err != nil {
		return nil, err
	}

	return &gatewayPb.LoginResponse{
		User:   mapper.UserToPb(user),
		Tokens: mapper.TokenPairToPb(tokens),
	}, nil
}

func (s *Server) Logout(
	ctx context.Context,
	request *gatewayPb.LogoutRequest,
) (*emptypb.Empty, error) {
	err := s.gatewayService.Logout(ctx, request.GetRefreshToken())

	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) Refresh(
	ctx context.Context,
	request *gatewayPb.RegisterRequest,
) (*gatewayPb.RefreshResponse, error) {
	tokens, err := s.gatewayService.Refresh(ctx, request.GetRefreshToken())

	if err != nil {
		return nil, err
	}

	return &gatewayPb.RefreshResponse{
		TokenPair: mapper.TokenPairToPb(tokens),
	}, nil
}

func (s *Server) ValidateToken(
	ctx context.Context,
	request *gatewayPb.ValidateTokenRequest,
) (*gatewayPb.ValidateTokenResponse, error) {
	userID, isValid, err := s.gatewayService.ValidateToken(ctx, request.GetAccessToken())

	if err != nil {
		return nil, err
	}

	return &gatewayPb.ValidateTokenResponse{
		UserId:  userID,
		IsValid: isValid,
	}, nil
}

func (s *Server) CreateUser(
	ctx context.Context,
	request *gatewayPb.CreateUserRequest,
) (*emptypb.Empty, error) {
	user := mapper.PbToUserCreate(request.GetUser())

	if err := s.gatewayService.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) UpdateUser(
	ctx context.Context,
	request *gatewayPb.UpdateUserRequest,
) (*emptypb.Empty, error) {
	user := mapper.PbToUserUpdate(request.GetUser())

	if err := s.gatewayService.UpdateUser(ctx, request.GetUserId(), user); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) UpdateCurrentUser(
	ctx context.Context,
	request *gatewayPb.UpdateCurrentUserRequest,
) (*emptypb.Empty, error) {
	userID, err := interceptor.GetUserIDFromContext(ctx)

	if err != nil {
		return nil, err
	}

	user := mapper.PbToUserUpdate(request.GetUser())

	if err := s.gatewayService.UpdateUser(ctx, userID, user); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) DeleteUser(
	ctx context.Context,
	request *gatewayPb.DeleteUserRequest,
) (*emptypb.Empty, error) {
	if err := s.gatewayService.DeleteUser(ctx, request.GetUserId()); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) DeleteCurrentUser(
	ctx context.Context,
	request *emptypb.Empty,
) (*emptypb.Empty, error) {
	userID, err := interceptor.GetUserIDFromContext(ctx)

	if err != nil {
		return nil, err
	}

	if err := s.gatewayService.DeleteUser(ctx, userID); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) GetUser(
	ctx context.Context,
	request *gatewayPb.GetUserRequest,
) (*gatewayPb.GetUserResponse, error) {
	result, err := s.gatewayService.GetUser(ctx, request.GetUserId())

	if err != nil {
		return nil, err
	}

	return &gatewayPb.GetUserResponse{
		User: mapper.UserToPb(result),
	}, nil
}

func (s *Server) GetCurrentUser(
	ctx context.Context,
	request *emptypb.Empty,
) (*gatewayPb.GetCurrentUserResponse, error) {
	userID, err := interceptor.GetUserIDFromContext(ctx)

	if err != nil {
		return nil, err
	}

	result, err := s.gatewayService.GetUser(ctx, userID)

	if err != nil {
		return nil, err
	}

	return &gatewayPb.GetCurrentUserResponse{
		User: mapper.UserToPb(result),
	}, nil
}

func (s *Server) GetUsers(
	ctx context.Context,
	request *gatewayPb.GetUsersRequest,
) (*gatewayPb.GetUserResponse, error) {
	pagination := request.GetPagination()
	limit := int(pagination.GetLimit())
	offset := int(pagination.GetOffset())

	result, err := s.gatewayService.GetUsers(ctx, limit, offset)

	if err != nil {
		return nil, err
	}

	return &gatewayPb.GetUsersResponse{
		Users:      mapper.UsersToPbs(result),
		Pagination: pagination,
	}, nil
}

func (s *Server) Deposit(
	ctx context.Context,
	request *gatewayPb.DepositRequest,
) (*emptypb.Empty, error) {
	userID, err := interceptor.GetUserIDFromContext(ctx)

	if err != nil {
		return nil, err
	}

	err = s.gatewayService.Deposit(ctx, userID, request.GetAmount())

	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) Withdraw(
	ctx context.Context,
	request *gatewayPb.WithdrawRequest,
) (*emptypb.Empty, error) {
	userID, err := interceptor.GetUserIDFromContext(ctx)

	if err != nil {
		return nil, err
	}

	err = s.gatewayService.Withdraw(ctx, userID, request.GetAmount())

	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) Transfer(
	ctx context.Context,
	request *gatewayPb.TransferRequest,
) (*emptypb.Empty, error) {
	userID, err := interceptor.GetUserIDFromContext(ctx)

	if err != nil {
		return nil, err
	}

	err = s.gatewayService.Transfer(
		ctx, 
		userID, 
		request.GetRecipient(), 
		request.GetAmount(),
	)

	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) GetTransactions(
	ctx context.Context,
	request *gatewayPb.GetTransactionsRequest,
) (*gatewayPb.GetTransactionsResponse, error) {
	filters := mapper.PbToTransactionFilters(request)

	pagination := request.GetPagination()
	limit := int(pagination.GetLimit())
	offset := int(pagination.GetOffset())

	transactions, err := s.gatewayService.GetTransactions(
		ctx,
		request.GetUserId(),
		filters,
		limit,
		offset,
	)

	if err != nil {
		return nil, err
	}

	transactionsPb := mapper.TransactionsToPb(transactions)

	return &gatewayPb.GetTransactionsResponse{
		Transactions: transactionsPb,
	}, nil
}