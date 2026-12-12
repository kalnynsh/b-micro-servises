package mapper

import (
	"strconv"

	"transaction/internal/model"

	transactionPb "github.com/kalnynsh/ms_contracts/transaction/go"
	timestampPb "google.golang.org/protobuf/types/known/timestamppb"
)

func TransactionToPb(
	transaction model.Transaction,
) *transactionPb.Transaction {
	return &transactionPb.Transaction{
		Id:        strconv.FormatUint(transaction.ID, 10),
		Type:      string(transaction.Type),
		Status:    string(transaction.Status),
		CreatedAt: timestampPb.New(transaction.CreatedAt),
		UpdatedAt: timestampPb.New(transaction.UpdatedAt),
	}
}

func TransactionDetailsToPb(
	details model.TransactionDetails,
) *transactionPb.TransactionDetails {
	entries := make([]*transactionPb.TransactionEntry, len(details.Entries))

	for i, entry := range details.Entries {
		entries[i] = &transactionPb.TransactionEntry{
			Id:            strconv.FormatUint(entry.ID, 10),
			TransactionId: strconv.FormatUint(entry.TransactionID, 10),
			AccountId:     strconv.FormatUint(entry.AccountID, 10),
			Direction:     string(entry.Direction),
			Amount:        entry.Amount,
		}
	}

	return &transactionPb.TransactionDetails{
		Transaction: TransactionToPb(details.Transaction),
		Entries:     entries,
	}
}

func TransactionDetailsToPbs(
	details []model.TransactionDetails,
) []*transactionPb.TransactionDetails {
	pbs := make([]*transactionPb.TransactionDetails, len(details))

	for i, detail := range details {
		pbs[i] = TransactionDetailsToPb(detail)
	}

	return pbs
}

func TransactionsRequestToParams(
	request *transactionPb.GetTransactionRequest,
) model.GetTransactionsParams {
	params := model.GetTransactionsParams{
		Limit:  10,
		Offset: 0,
	}

	if request.Pagination != nil {
		params.Limit = int(request.Pagination.Limit)
		params.Offset = int(request.Pagination.Offset)
	}

	if request.UserId != nil {
		params.UserID = request.UserId
	}

	if request.Type != nil {
		params.Type = request.Type
	}

	if request.Status != nil {
		params.Status = request.Status
	}

	if request.DateFrom != nil {
		dateFrom := request.DateFrom.AsTime()
		params.DateFrom = &dateFrom
	}

	if request.DateTo != nil {
		dateTo := request.DateTo.AsTime()
		params.DateTo = &dateTo
	}

	return params
}
