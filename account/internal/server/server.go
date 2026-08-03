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
	logger *zerolog.Logger
}

func New(
	accountService AccountService, 
	logger *zerolog.Logger,
) *Server {
	return &Server{
		accountService: accountService,
		logger: logger,
	}
}

type AccountService interface {
	CreateUser(ctx context.Context, user model.CreateUser) error
	UpdateUser(ctx context.Context, userID uint64, user model.UpdateUser) error
	DeleteUser(ctx context.Context, userId uint64) error
	GetUser(ctx context.Context, userID uint64) (model.User, error)
	GetUsers(ctx context.Context, limit int, offset int) ([]model.User, error)
}

func (s *Server) CreateUser(
	ctx context.Context, 
	req *accountpb.CreateUser,
) (*emptypb.Empty, error) {
	user := mapper.PbToUserCreate(req.GetUser())

	if err := s.accountService.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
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
	req * accountpb.DeleteUserRequest,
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
