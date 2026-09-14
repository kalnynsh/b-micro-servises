package account

import (
	"context"
	"fmt"
	"gateway/internal/model"

	accountPb "github.com/kalnynsh/ms_contracts/account/go"
	pagination "github.com/kalnynsh/ms_contracts/auth/contracts/pagination/go"
)

type Service struct {
	client accountPb.AccountClient
}

func New(client accountPb.AccountClient) *Service {
	return &Service{
		client: client,
	}
}

func (s *Service) GetUser(
	ctx context.Context,
	userID uint64,
) (model.User, error) {
	user, err := s.client.GetUser(ctx, &accountPb.GetUserRequest{UserId: userID})

	if err != nil {
		return model.User{}, fmt.Errorf("failed get user: %w", err)
	}

	return PbToUser(user.User), nil
}

func (s *Service) GetUsers(
	ctx context.Context,
	limit uint32,
	offset uint32,
) ([]model.User, error) {
	users, err := s.client.GetUsers(
		ctx,
		&accountPb.GetUsersRequest{
			Pagination: &pagination.Pagination{
				Limit:  limit,
				Offset: offset,
			},
		})

	if err != nil {
		return nil, fmt.Errorf("failed get users: %w", err)
	}

	return PbsToUsers(users.Users), nil
}

func (s *Service) CreateUser(ctx context.Context, user model.User) (model.User, error) {
	result, err := s.client.CreateUser(ctx, &accountPb.CreateUserRequest{
		User: UserCreateToPb(user),
	})

	if err != nil {
		return model.User{}, fmt.Errorf("failed create user: %w", err)
	}

	return PbToUser(result.User), nil
}

func (s *Service) UpdateUser(
	ctx context.Context,
	userID uint64,
	user model.UpdateUser, 
) error {
	_, err := s.client.
	UpdateUser(
		ctx, 
		&accountPb.UpdateUserRequest{
			UserId: userID,
			User: UserUpdateToPb(user),
	},)

	if err != nil {
		return fmt.Errorf("failed update user: %w", err)
	}

	return  nil
}

func (s *Service) DeleteUser(ctx context.Context, userID uint64) error {
	_, err := s.client.DeleteUser(ctx, &accountPb.DeleteUserRequest{UserId: userID})

	if err != nil {
		return fmt.Errorf("failed delete user: %w", err)
	}

	return nil
}

func PbsToUsers(pbs []*accountPb.User) []model.User {
	users := make([]model.User, len(pbs))

	for i, pb := range pbs {
		users[i] = PbToUser(pb)
	}

	return users
}

func PbToUser(userPb *accountPb.User) model.User {
	return model.User{
		ID:         userPb.Id,
		Login:      userPb.Login,
		Email:      userPb.Email,
		Phone:      userPb.Phone,
		FirstName:  userPb.FirstName,
		LastName:   userPb.LastName,
		MiddleName: userPb.MiddleName,
		Age:        userPb.Age,
		Balance:    userPb.Balance,
		CreatedAt:  userPb.CreatedAt.AsTime(),
		UpdatedAt:  userPb.CreatedAt.AsTime(),
	}
}

func UserCreateToPb(user model.User) *accountPb.CreateUser {
	return &accountPb.CreateUser{
		Login:      user.Login,
		Email:      user.Email,
		Phone:      user.Phone,
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		MiddleName: user.MiddleName,
		Age:        user.Age,
	}
}

func UserUpdateToPb(user model.UpdateUser) *accountPb.User {
	return &accountPb.User{
		Email:      user.Email,
		Phone:      user.Phone,
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		MiddleName: user.MiddleName,
		Age:        user.Age,
	}
}
