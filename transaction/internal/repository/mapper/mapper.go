package mapper

import (
	"transaction/internal/model"
	repoModel "transaction/internal/repository/model"
)

func TransactionToRepoTransaction(
	transaction model.Transaction,
) repoModel.Transaction {
	return repoModel.Transaction{
		ID:        transaction.ID,
		UserID:    transaction.UserID,
		Amount:    transaction.Amount,
		Status:    string(transaction.Status),
		Type:      string(transaction.Type),
		CreatedAt: transaction.CreatedAt,
		UpdatedAt: transaction.UpdatedAt,
	}
}

func RepoTransactionToTransaction(
	transaction repoModel.Transaction,
) model.Transaction {
	return model.Transaction{
		ID:        transaction.ID,
		UserID:    transaction.UserID,
		Amount:    transaction.Amount,
		Status:    model.TransactionStatus(transaction.Status),
		Type:      model.TransactionType(transaction.Type),
		CreatedAt: transaction.CreatedAt,
		UpdatedAt: transaction.UpdatedAt,
	}
}

func RepoTransactionsToTransactions(
	transactions []repoModel.Transaction,
) []model.Transaction {
	result := make([]model.Transaction, len(transactions))

	for i, transaction := range transactions {
		result[i] = RepoTransactionToTransaction(transaction)
	}

	return result
}

func UpdateTransactionToRepoTransaction(
	transaction model.UpdateTransaction,
) repoModel.Transaction {
	return repoModel.Transaction{
		Status: string(transaction.Status),
	}
}

func TransactionEntryToRepoTransactionEntry(
	entry model.TransactionEntry,
) repoModel.TransactionEntry {
	return repoModel.TransactionEntry{
		ID:            entry.ID,
		TransactionID: entry.TransactionID,
		AccountID:     entry.AccountID,
		Direction:     string(entry.Direction),
		Amount:        entry.Amount,
		CreatedAt:     entry.CreatedAt,
		UpdatedAt:     entry.UpdatedAt,
	}
}

func RepoTransactionEntryToTransactionEntry(
	entry repoModel.TransactionEntry,
) model.TransactionEntry {
	return model.TransactionEntry{
		ID:            entry.ID,
		TransactionID: entry.TransactionID,
		AccountID:     entry.AccountID,
		Direction:     model.TransactionEntryDirection(entry.Direction),
		Amount:        entry.Amount,
		CreatedAt:     entry.CreatedAt,
		UpdatedAt:     entry.UpdatedAt,
	}
}

func RepoTransactionEntriesToTransactionEntries(
	entries []repoModel.TransactionEntry,
) []model.TransactionEntry {
	result := make([]model.TransactionEntry, len(entries))

	for i, entry := range entries {
		result[i] = RepoTransactionEntryToTransactionEntry(entry)
	}

	return result
}

func CreateTransactionEntryToRepoTransactionEntry(
	entry model.CreateTransactionEntry,
) repoModel.TransactionEntry {
	return repoModel.TransactionEntry{
		TransactionID: entry.TransactionID,
		AccountID:     entry.AccountID,
		Direction:     string(entry.Direction),
		Amount:        entry.Amount,
	}
}
