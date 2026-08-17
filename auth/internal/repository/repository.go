package repository

import (
	"auth/internal/model"
	"auth/internal/repository/mapper"
	repositoryModel "auth/internal/repository/model"
	"context"
	"errors"
	"fmt"
	"time"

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
		Clauses(clause.OnConflict{UpdateAll: true}).
		Create(&userRepo)

	if result.Error != nil {
		r.
			logger.
			Err(result.Error).
			Msg("failed to save user")

		return fmt.Errorf("failed to save user: %w", result.Error)
	}

	return nil
}

func (r *Repository) GetUserByID(ctx context.Context, userID uint64) (model.User, error) {
	var user repositoryModel.User

	result := r.db.WithContext(ctx).
		Model(&repositoryModel.User{}).
		Where("id = ?", userID).
		First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return model.User{}, fmt.Errorf("user with %w not found", userID)
	} else if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to get user by id: ", userID)

		return model.User{}, result.Error
	}

	return mapper.RepoUserToUser(user), nil
}

func (r *Repository) GetUserByLoginOrEmail(ctx context.Context, loginOrEmail string) (model.User, error) {
	var user repositoryModel.User

	result := r.db.WithContext(ctx).
		Model(&repositoryModel.User{}).
		Where("login = ? OR email = ?", loginOrEmail, loginOrEmail).
		First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return model.User{}, fmt.Errorf("user with email or login %w not found", loginOrEmail)
	} else if result.Error != nil {
		result.logger.Err(result.Error).Msg("failed to get user by loginOrEmail: ", loginOrEmail)

		return model.User{}, result.Error
	}

	return mapper.RepoUserToUser(user), nil
}

func (r *Repository) UpdateRefreshToken(ctx context.Context, token model.RefreshToken) error {
	repoRefreshToken := mapper.RefreshTokenToRepoRefresh(token)

	result := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"token", "expires_at", "revoked_at"}),
		}).
		Create(&repoRefreshToken)

	if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to update refresh token")

		return fmt.Errorf("failed to update refresh token: %w", result.Error)
	}

	return nil
}

func (r *Repository) GetRefreshToken(ctx context.Context, token string) (model.RefreshToken, error) {
	var refreshToken repositoryModel.RefreshToken

	result := r.db.WithContext(ctx).
		Model(&repositoryModel.RefreshToken{}).
		Where("token = ?", token).
		First(&refreshToken)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return model.RefreshToken{}, fmt.Errorf("refresh token: %w not found", token)
	}

	if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to get refresh token")

		return model.RefreshToken{}, result.Error
	}

	return mapper.RepoRefreshTokenToRefresh(refreshToken), nil
}

func (r *Repository) RevokeRefreshToken(ctx context.Context, token string) error {
	now := time.Now()

	result := r.db.WithContext(ctx).
		Model(&repositoryModel.RefreshToken{}).
		Where("token = ?", token).
		Update("revoked_at", now)

	if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to revoke refresh token")

		return fmt.Errorf("failed to revoke refresh token: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("refresh token: %w not found", token)
	}

	return nil
}

func (r *Repository) DeleteUser(ctx context.Context, userID uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&repositoryModel.RefreshToken{}).
			Where("user_id = ?", userID).
			Delete(&repositoryModel.RefreshToken{})

		if result.Error != nil {
			r.logger.Err(result.Error).Msg("failed to delete user`s refresh tokens")

			return fmt.Errorf("failed to delete user`s refresh tokens: %w", result.errors)
		}

		result = tx.Model(&repositoryModel.User{}).
			Where("id = ?", userID).
			Delete(&repositoryModel.User{})

		if result.Error != nil {
			r.logger.Err(result.Error).Msg("failed to delete user by ID")

			return fmt.Errorf("failed to delete user by ID: %w", result.Error)
		}

		if result.RowsAffected == 0 {
			return fmt.Errorf("user not found by ID: %d", userID)
		}

		return nil
	})
}
