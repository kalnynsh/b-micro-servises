package repository

import (
	"account/internal/model"
	"account/internal/repository/mapper"
	repomodel "account/internal/repository/model"
	"context"
	"errors"
	"fmt"

	"github.com/rs/zerolog"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

func NewRepository(db *gorm.DB, logger *zerolog.Logger) *Repository {
	return &Repository{
		db:     db,
		logger: logger,
	}
}

func (r *Repository) CreateUser(ctx context.Context, user model.User) error {
	userRepo := mapper.UserToRepoUser(user)

	result := r.db.WithContext(ctx).
		Clauses((clause.OnConflict{UpdateAll: true})).
		Create(&userRepo)

	if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to save user")

		return fmt.Errorf("failed to save user: %w", result.Error)
	}

	return nil
}

func (r *Repository) GetUser(ctx context.Context, userID uint64) (model.User, error) {
	var user repomodel.User

	result := r.db.WithContext(ctx).
		Model(&repomodel.User{}).
		Where("id = ?", userID).
		First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return model.User{}, fmt.Errorf("user not found")
	}

	if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to get user by id")
	}

	return mapper.RepoUserToUser(user), nil
}

func (r *Repository) GetUsers(ctx context.Context, limit int, offset int) ([]model.User, error) {
	var users []repomodel.User

	result := r.db.WithContext(ctx).
		Model(&repomodel.User{}).
		Offset(offset).
		Limit(limit).
		Find(&users)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("user not found")
	}

	if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to get users")
	}

	return mapper.RepoUsersToUsers(users), nil
}

func (r *Repository) DeleteUser(ctx context.Context, userID uint64) error {
	result := r.db.WithContext(ctx).
		Where("id = ?", userID).
		Delete(&repomodel.User{})

	if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to delete user by id")

		return fmt.Errorf("failed to delete user by id: %w", result.Error)
	}

	return nil
}

func (r *Repository) UpdateUser(ctx context.Context, userID uint64, user model.UpdateUser) error {
	result := r.db.WithContext(ctx).Where("id = ?", userID).Updates(user)

	if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to update user by id")

		return fmt.Errorf("failed to update user by id: %w", result.Error)
	}

	return nil
}

