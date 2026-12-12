package account

import (
	"context"
	"fmt"
	"strconv"

	accountpb "github.com/kalnynsh/ms_contracts/account/go"
)

type Service struct {
	client accountpb.AccountClient
}

func New(client accountpb.AccountClient) *Service {
	return &Service{
		client: client,
	}
}

func (s *Service) GetBalance(
	ctx context.Context,
	userID uint64,
) (int64, error) {
	result, err := s.client.GetBalance(
		ctx,
		&accountpb.GetBalanceRequest{
			UserID: userID,
		},
	)

	if err != nil {
		return 0, fmt.Errorf("failed to get account's balance: %w", err)
	}

	return result.Balance, nil
}

func (s *Service) Deposit(
	ctx context.Context,
	userID uint64,
	amount int64,
	operationID uint64,
) (int64, error) {
	result, err := s.client.Deposit(
		ctx,
		&accountpb.DepositRequest{
			UserId:      userID,
			Amount:      amount,
			OperationId: operationID,
		},
	)

	if err != nil {
		return 0, fmt.Errorf("failed to deposit account: %w", &err)
	}

	return result.Balance, nil
}

func (s *Service) Withdraw(
	ctx context.Context,
	userID uint64,
	amount int64,
	operationID uint64,
) (int64, error) {
	result, err := s.client.Withdraw(
		ctx,
		&accountpb.WithdrawRequest{
			UserId:      userID,
			Amount:      amount,
			OperationId: strconv.FormatUint(operationID, 10),
		},
	)

	if err != nil {
		return 0, fmt.Errorf("failed to withdraw account: %w", err)
	}

	return result.Balance, nil
}

func (s *Service) Transfer(
	ctx context.Context,
	userID uint64,
	recipient uint64,
	amount int64,
	operationID uint64,
) (string, error) {
	result, err := s.client.s.Transfer(
		ctx,
		&accountpb.TransferRequest{
			UserId:      userID,
			Recipient:   recipient,
			Amount:      amount,
			OperationId: strconv.FormatUint(operationID, 10),
		},
	)

	return result.Status, err
}
