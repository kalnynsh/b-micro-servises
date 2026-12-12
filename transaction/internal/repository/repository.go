package repository

import (
	"context"
	"errors"
	"fmt"

	"transaction/internal/repository/mapper"
	"transaction/internal/model"
	repoModel "transaction/internal/repository/model"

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

func (r *Repository) GetTransactions(
	ctx context.Context,
	params model.GetTransactionsParams,
) ([]model.Transaction, error) {
	var transactions []repoModel.Transaction

	query := r.db.WithContext(ctx).Model(&repoModel.Transaction{})

	if params.UserID != nil {
		query = query.Where("user_id = ?", *params.UserID)
	}

	if params.Type != nil {
		query = query.Where("type = ?", *params.Type)
	}

	if params.Status != nil {
		query = query.Where("status = ?", *params.Status)
	}

	if params.DateFrom != nil {
		query = query.Where("created_at >= ?", *params.DateFrom)
	}

	if params.DateTo != nil {
		query = query.Where("created_at <= ?", *params.DateTo)
	}

	result := query.
		Offset(params.Offset).
		Limit(params.Limit).
		Order("created_at DESC").
		Find(&transactions)

	if result.Error != nil {
		r.
			logger.
			Err(result.Error).
			Msg("failed to get transactions")

		return nil, fmt.Errorf(
			"failed to get transactions: %w",
			result.Error,
		)
	}

	return mapper.RepoTransactionsToTransactions(transactions), nil
}

func (r *Repository) GetTransactionDetails(
	ctx context.Context,
	transactionID uint64,
) (model.TransactionDetails, error) {
	var transaction repoModel.Transaction

	result := r.db.WithContext(ctx).
		Model(&repoModel.Transaction{}).
		Where("id = ?", transactionID).
		First(&transaction)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return model.TransactionDetails{}, fmt.Errorf("transaction not found")
	} else if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to get transaction")

		return model.TransactionDetails{},
			fmt.Errorf("failed to get transaction: %w", result.Error)
	}

	var entries []repoModel.TransactionEntry

	result = r.db.WithContext(ctx).
		Model(&repoModel.TransactionEntry{}).
		Where("transaction_id = ?", transactionID).
		Order("created_at DESC").
		Find(&entries)

	if result.Error != nil {
		r.logger.Err(result.Error).Msg("failed to get transaction entries")

		return model.TransactionDetails{},
			fmt.Errorf("failed to get transaction entries: %w", result.Error)
	}

	return model.TransactionDetails{
		Transaction: mapper.RepoTransactionToTransaction(transaction),
		Entries:     mapper.RepoTransactionEntriesToTransactionEntries(entries),
	}, nil
}

func (r *Repository) Deposit(
	ctx context.Context,
	params model.DepositParams,
) (model.TransactionDetails, error) {
	var result model.TransactionDetails

	err := r.db.WithContext(ctx).
		Transaction(func(tx *gorm.DB) error {
			transaction := model.Transaction{
				UserID: params.UserID,
				Amount: int64(params.Amount * 100),
				Status: model.TransactionStatusPending,
				Type:   model.TransactionTypeDeposit,
			}

			repoTransaction := mapper.TransactionToRepoTransaction(transaction)

			result := tx.Clause(clause.OnConflict{UpdateAll: true}).
				Create(&repoTransaction)

			if result.Error != nil {
				r.logger.Err(result.Error).
					Msg("failed to create deposit's transaction")

				return fmt.Errorf("failed to create deposit's transaction: %w", result.Error)
			}

			entry := model.TransactionEntry{
				TransactionID: repoTransaction.ID,
				AccountID:     params.UserID,
				Direction:     model.TransactionEntryDirectionDebit,
				Amount:        params.Amount,
			}

			entryRepo := mapper.TransactionEntryToRepoTransactionEntry(entry)

			result = tx.Clause(clause.OnConflict{UpdateAll: true}).
				Create(&entryRepo)

			if result.Error != nil {
				r.logger.Err(result.Error).
					Msg("failed to create deposit's transaction entry")

				return fmt.Errorf("failed to create deposit's transaction entry: %w", result.Error)
			}

			repoTransaction.Status = string(model.TransactionStatusPending)

			result = model.TransactionDetails{
				Transaction: mapper.RepoTransactionToTransaction(repoTransaction),
				Entries: []model.TransactionEntry{
					mapper.RepoTransactionEntryToTransactionEntry(entryRepo),
				},
			}

			return nil
		})

	if err != nil {
		return model.TransactionDetails{}, err
	}

	return result, nil
}

func (r *Repository) Withdraw(
	ctx context.Context,
	params model.WithdrawParams,
) (model.TransactionDetails, error) {
	var result model.TransactionDetails

	err := r.db.WithContext(ctx).
		Transaction(func(tx *gorm.DB) error {
			transaction := model.Transaction{
				UserID: params.AccountID,
				Amount: int64(params.Amount * 100),
				Status: model.TransactionStatusPending,
				Type:   model.TransactionTypeWithdraw,
			}

			repoTransaction := mapper.TransactionToRepoTransaction(transaction)

			result := tx.Clause(clause.OnConflict{UpdateAll: true}).
				Create(&repoTransaction)

			if result.Error != nil {
				r.logger.
					Err(result.Error).
					Msg("failed to create withdraw's transaction")

				return fmt.Errorf("failed to create withdraw's transaction: %w", result.Error)
			}

			entry := model.TransactionEntry{
				TransactionID: repoTransaction.ID,
				AccountID:     params.AccountID,
				Direction:     model.TransactionEntryDirectionCredit,
				Amount:        params.Amount,
			}

			entryRepo := mapper.TransactionEntryToRepoTransactionEntry(entry)

			result = tx.Clause(clause.OnConflict{UpdateAll: true}).
				Create(&entryRepo)

			if result.Error != nil {
				r.logger.
					Err(result.Error).
					Msg("failed to create withdraw's transaction entry")

				return fmt.Errorf("failed to create withdraw's transaction entry: %w", result.Error)
			}

			repoTransaction.Status = string(model.TransactionStatusPending)

			result = model.TransactionDetails{
				Transaction: mapper.RepoTransactionToTransaction(repoTransaction),
				Entries: []model.TransactionEntry{
					mapper.RepoTransactionEntryToTransactionEntry(entryRepo),
				},
			}

			return nil
		})

	if err != nil {
		return model.TransactionDetails{}, err
	}

	return result, nil
}

func (r *Repository) Transfer(
	ctx context.Context,
	params model.TransferParams,
) (model.TransactionDetails, error) {
	var transactionDetails model.TransactionDetails

	err := r.db.
		WithContext(ctx).
		Transaction(func(tx *gorm.DB) error {
			transaction := model.Transaction{
				UserID: params.UserID,
				Amount: int64(params.Amount * 100),
				Status: model.TransactionStatusPending,
				Type:   model.TransactionTypeTransfer,
			}

			repoTransaction := mapper.TransactionToRepoTransaction(transaction)

			resultCreate := tx.
				Clause(clause.OnConflict{UpdateAll: true}).
				Create(&repoTransaction)

			if resultCreate.Error != nil {
				r.logger.Err(resultCreate.Error).
					Msg("failed to create transfer's transaction")

				return fmt.Errorf("failed to create transfer's transaction: %w", resultCreate.Error)
			}

			creditEntry := model.TransactionEntry{
				TransactionID: repoTransaction.ID,
				AccountID:     repoTransaction.UserID,
				Direction:     model.TransactionEntryDirectionCredit,
				Amount:        params.Amount,
			}

			creditEntryRepo := mapper.TransactionEntryToRepoTransactionEntry(creditEntry)
				
			resultCreateCreditEntry := tx.
				Clause(clause.OnConflict{UpdateAll: true}).
				Create(&creditEntryRepo)

			if resultCreateCreditEntry.Error != nil {
				r.logger.Err(resultCreateCreditEntry.Error).
					Msg("failed to create transfer's credit entry")

				return fmt.Errorf("failed to create transfer's credit entry: %w", resultCreateCreditEntry.Error)
			}

			debitEntry := model.TransactionEntry{
				TransactionID: repoTransaction.ID,
				AccountID:     params.Recipient,
				Direction:     model.TransactionEntryDirectionDebit,
				Amount:        params.Amount,
			}

			debitEntryRepo := mapper.TransactionEntryToRepoTransactionEntry(debitEntry)

			resultCreateDebitEntry := tx.
				Clause(clause.OnConflict{UpdateAll: true}).
				Create(&debitEntryRepo)

			if resultCreateDebitEntry.Error != nil {
				r.logger.Err(resultCreateDebitEntry.Error).
					Msg("failed to create transfer's debit entry")

				return fmt.Errorf("failed to create transfer's debit entry: %w", resultCreateDebitEntry.Error)
			}

			repoTransaction.Status = string(model.TransactionStatusPending)

			transactionDetails = model.TransactionDetails{
				Transaction: mapper.RepoTransactionToTransaction(repoTransaction),
				Entries: []model.TransactionEntry{
					mapper.RepoTransactionEntryToTransactionEntry(creditEntryRepo),
					mapper.RepoTransactionEntryToTransactionEntry(debitEntryRepo),
				},
			}

			return nil
		})

	if err != nil {
		return model.TransactionDetails{}, err
	}

	return transactionDetails, nil
}

func (r *Repository) UpdateTransactionStatus(
	ctx context.Context,
	transactionID uint64,
	status model.TransactionStatus,
) error {
	updateData := mapper.UpdateTransactionToRepoTransaction(
		model.UpdateTransaction{
			Status: status,
		},
	)

	result := r.db.WithContext(ctx).
		Model(&repoModel.Transaction{}).
		Where("id = ?", transactionID).
		Updates(&updateData)

	if result.Error != nil {
		r.logger.
			Err(result.Error).
			Uint64("transaction_id", transactionID).
			Str("status", string(status)).
			Msg("failed to update transaction status")

		return fmt.Errorf("failed to update transaction status: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("transaction with id %d not found", transactionID)
	}

	return nil
}
