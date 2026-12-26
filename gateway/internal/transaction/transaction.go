package transaction

import (
	"context"
	"fmt"
	"gateway/internal/model"
	"strconv"

	pagination "github.com/kalnynsh/ms_contracts/pagination/go"
	transactionPb "github.com/kalnynsh/ms_contracts/transaction/go"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Service struct {
	client transactionPb.TransactionServiceClient
}

func New(client transactionPb.TransactionServiceClient) *Service {
	return &Service{
		client: client,
	}
}

func (s *Service) Deposit(
	ctx context.Context,
	userID uint64,
	amount uint64,
) error {
	_, err := s.client.
		Deposit(
			ctx,
			&transactionPb.DepositRequest{
				UseId:  userID,
				Amount: amount,
			},
		)

	if err != nil {
		return fmt.Errorf("failed make deposit: %w", err)
	}

	return nil
}

func (s *Service) Withdraw(
	ctx context.Context,
	userID uint64,
	amount uint64,
) error {
	_, err := s.client.
		Withdraw(
			ctx,
			&transactionPb.DepositRequest{
				UseId:  userID,
				Amount: amount,
			},
		)

	if err != nil {
		return fmt.Errorf("failed make withdraw: %w", err)
	}

	return nil
}

func (s *Service) Transfer(
	ctx context.Context,
	fromUserID uint64,
	toUserID uint64,
	amount uint64,
) error {
	_, err := s.client.
		Transfer(
			ctx,
			&transactionPb.TransferRequest{
				UserId:    fromUserID,
				Recipient: toUserID,
				Amount:    amount,
			},
		)

	if err != nil {
		return fmt.Errorf("failed transfer: %w", err)
	}

	return nil
}

func (s *Service) GetTransactions(
	ctx context.Context,
	userID uint64,
	filters model.TransactionFilters,
	limit uint32,
	offset uint32,
) ([]model.Transaction, error) {
	request := &transactionPb.GetTransactionsRequest{}

	if userID != 0 {
		request.UserId = &userID
	}

	if limit != 0 || offset != 0 {
		request.Pagination = &pagination.Pagination{
			Limit:  limit,
			Offset: offset,
		}
	}

	if filters.Type != nil {
		request.Type = filters.Type
	}

	if filters.Status != nil {
		request.Status = filters.Status
	}

	if filters.DateFrom != nil {
		request.DateFrom = timestamppb.New(*filters.DateFrom)
	}

	if filters.DateTo != nil {
		request.DateTo = timestamppb.New(*filters.DateTo)
	}

	transactions, err := s.client.GetTransactions(ctx, request)

	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}

	return PbsToTransactions(transactions.Transactions), nil
}

func PbsToTransactions(pbs []*transactionPb.TransactionDetails) []model.Transaction {
	transactions := make([]model.Transaction, len(pbs))

	for i, pb := range pbs {
		transactions[i] = PbToTransaction(pb.Transaction)
	}

	return transactions
}

func PbToTransaction(pb *transactionPb.Transaction) model.Transaction {
	return model.Transaction{
		ID:        parseUint64FromString(pb.Id),
		Type:      pb.Type,
		Status:    pb.Status,
		CreatedAt: pb.CreatedAt.AsTime(),
		UpdatedAt: pb.UpdatedAt.AsTime(),
	}
}

func parseUint64FromString(s string) uint64 {
	if s == "" {
		return 0
	}

	id, err := strconv.ParseUint(s, 10, 64)

	if err != nil {
		return 0
	}

	return id
}
