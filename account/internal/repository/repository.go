package repository

import (
	"account/internal/model"
	"account/internal/repository/mapper"
	repoModel "account/internal/repository/model"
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

func (r *Repository) CreateUser(ctx context.Context, user model.User) (model.User, error) {
	userRepo := mapper.UserToRepoUser(user)

	result := r.db.WithContext(ctx).
		Clauses((clause.OnConflict{UpdateAll: true})).
		Create(&userRepo)

	if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to save user")

		return model.User{}, fmt.Errorf("failed to save user: %w", result.Error)
	}

	return mapper.RepoUserToUser(userRepo), nil
}

func (r *Repository) GetUser(ctx context.Context, userID uint64) (model.User, error) {
	var user repoModel.User

	result := r.db.WithContext(ctx).
		Model(&repoModel.User{}).
		Where("id = ? AND is_deleted = ?", userID, false).
		First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return model.User{}, fmt.Errorf("user not found")
	}

	if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to get user by id")
	}

	return mapper.RepoUserToUser(user), nil
}

func (r *Repository) GetUsers(
	ctx context.Context,
	limit int, offset int,
) ([]model.User, error) {
	var users []repoModel.User

	result := r.db.WithContext(ctx).
		Model(&repoModel.User{}).
		Where("is_deleted = ?", false).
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
		Model(&repoModel.User{}).
		Where("id = ?", userID).
		Update("is_deleted", true)

	if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to delete user by id")

		return fmt.Errorf("failed to delete user by id: %w", result.Error)
	}

	return nil
}

func (r *Repository) UpdateUser(
	ctx context.Context,
	userID uint64,
	user model.UpdateUser,
) error {
	repoUser := mapper.UpdateUserToRepoUser(user)

	result := r.db.WithContext(ctx).
		Model(&repoModel.User{}).
		Where("id = ? AND is_deleted = ?", userID, false).
		Updates(repoUser)

	if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to update user by id")

		return fmt.Errorf("failed to update user by id: %w", result.Error)
	}

	return nil
}

func (r *Repository) GetBalance(
	ctx context.Context,
	userID uint64,
) (float32, error) {
	var user repoModel.User

	result := r.db.WithContext(ctx).
		Model(&repoModel.User{}).
		Select("balance").
		Where("id = ? AND is_deleted = ?", userID, false).
		First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return 0, fmt.Errorf("user not found")
	}

	if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to get user balance by userID")

		return 0, fmt.Errorf("failed to get user balance by userID: %w", result.Error)
	}

	return user.Balance, nil
}

func (r *Repository) UpdateBalance(
	ctx context.Context,
	userID uint64,
	amount float32,
	operationType model.BalanceOperationType,
) (float32, float32, error) {
	var user repoModel.User

	result := r.db.WithContext(ctx).
		Model(&repoModel.User{}).
		Where("id = ? AND is_deleted =?", userID, false).
		First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return 0, 0, fmt.Errorf("user not found by id")
	}

	if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to get user for balance update")

		return 0, 0, fmt.Errorf("failed to get user for balance update: %w", result.Error)
	}

	oldBalance := user.Balance
	var newBalance float32

	switch operationType {
	case model.BalanceOperationTypeDeposit:
		newBalance = oldBalance + amount
	case model.BalanceOperationTypeCredit:
		newBalance = oldBalance - amount

		if newBalance < 0 {
			return 0, 0, fmt.Errorf(
				"insufficient balance: current balance %.2f, requested amount %.2f",
				oldBalance,
				amount,
			)
		}

	default:
		return 0, 0, fmt.Errorf("invalid balance operation type: %s", operationType)
	}

	result = r.db.WithContext(ctx).
		Model(&repoModel.User{}).
		Where("id = ? AND is_deleted = ?", userID, false).
		Update("balance", newBalance)

	if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to update user balance")

		return 0, 0, fmt.Errorf("failed to update user balance: %w", result.Error)
	}

	return oldBalance, newBalance, nil
}

func (r *Repository) TransferBalance(
	ctx context.Context,
	fromUserID uint64,
	toUserID uint64,
	amount float32,
) error {
	if amount <= 0 {
		return fmt.Errorf("transfer's amount must be positive")
	}

	if fromUserID == toUserID {
		return fmt.Errorf("cannot transfer money to the same user")
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var toUser repoModel.User

		result := tx.Model(&repoModel.User{}).
			Where("id = ? AND is_delete = ?", toUserID, false).
			First(&toUser)

		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return fmt.Errorf("recipient user not found")
		}

		if result.Error != nil {
			return fmt.Errorf("failed to get recipient user: %w", result.Error)
		}

		var fromUser repoModel.User

		result = tx.Model(&repoModel.User{}).
			Where("id = ? AND is_deleted = ?", fromUserID, false).
			First(&fromUser)

		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return fmt.Errorf("sender user not found")
		}

		if result.Error != nil {
			return fmt.Errorf("failed to get sender user: %w", result.Error)
		}

		if fromUser.Balance < amount {
			return fmt.Errorf(
				"insufficient balance: current balance %.2f, transfer amount %.2f",
				fromUser.Balance,
				amount,
			)
		}

		result = tx.Model(&repoModel.User{}).
			Where("id = ? AND is_deleted = ?", fromUserID, false).
			Update("balance", fromUser.Balance-amount)

		if result.Error != nil {
			return fmt.Errorf("failed to deduct from sender balance: %w", result.Error)
		}

		result = tx.Model(&repoModel.User{}).
			Where("id = ? AND is_deleted = ?", toUserID, false).
			Update("balance", toUser.Balance+amount)

		if result.Error != nil {
			return fmt.Errorf("failed add to recipient balance: %w", result.Error)
		}

		return nil
	})
}
