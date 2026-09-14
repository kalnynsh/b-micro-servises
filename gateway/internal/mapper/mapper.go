package mapper

import (
	"gateway/internal/model"
	"strconv"
	"time"

	accountPb "github.com/kalnynsh/ms_contracts/account/go"
	authPb "github.com/kalnynsh/ms_contracts/auth/go"
	gatewayPb "github.com/kalnynsh/ms_contracts/gateway/go"
	transactionPb "github.com/kalnynsh/ms_contracts/transaction/go"
	"google.golang.org/protobuf/types/known/timestamppb"
)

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
		UpdatedAt:  userPb.UpdatedAt.AsTime(),
	}
}

func UserToPb(user model.User) *accountPb.User {
	return &accountPb.User{
		Id:         user.ID,
		Login:      user.Login,
		Email:      user.Email,
		Phone:      user.Phone,
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		MiddleName: user.MiddleName,
		Age:        user.Age,
		Balance:    user.Balance,
		CreatedAt:  timestamppb.New(user.CreatedAt),
		UpdatedAt:  timestamppb.New(user.UpdatedAt),
	}
}

func UsersToPbs(users []model.User) []*accountPb.User {
	pbs := make([]*accountPb.User, len(users))

	for i, user := range users {
		pbs[i] = UserToPb(user)
	}

	return pbs
}

func PbsToUsers(pbs []*accountPb.User) []model.User {
	users := make([]model.User, len(pbs))

	for i, pb := range pbs {
		users[i] = PbToUser(pb)
	}

	return users
}

func PbToUserCreate(accountPbUser *accountPb.CreateUser) model.CreateUser {
	return model.CreateUser{
		Login:      accountPbUser.Login,
		Email:      accountPbUser.Email,
		Phone:      accountPbUser.Phone,
		FirstName:  accountPbUser.FirstName,
		LastName:   accountPbUser.LastName,
		MiddleName: accountPbUser.MiddleName,
		Age:        accountPbUser.Age,
	}
}

func PbToUserUpdate(userPb *accountPb.User) model.UpdateUser {
	return model.UpdateUser{
		Email:      userPb.Email,
		Phone:      userPb.Phone,
		FirstName:  userPb.FirstName,
		LastName:   userPb.LastName,
		MiddleName: userPb.MiddleName,
		Age:        userPb.Age,
	}
}

func TokenPairToPb(tokenPair model.TokenPair) *authPb.TokenPair {
	return &authPb.TokenPair{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
	}
}

func PbToTokenPair(pb *authPb.TokenPair) model.TokenPair {
	return model.TokenPair{
		AccessToken:  pb.AccessToken,
		RefreshToken: pb.RefreshToken,
	}
}

func CreateUserToUser(user model.CreateUser) model.User {
	return model.User{
		Login:      user.Login,
		Email:      user.Email,
		Phone:      user.Phone,
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		MiddleName: user.MiddleName,
		Age:        user.Age,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}

func PbToTransactionFilters(request *gatewayPb.GetTransactionsRequest) model.TransactionFilters {
	filters := model.TransactionFilters{}

	if request.GetType() != "" {
		typeValue := request.GetType()
		filters.Type = &typeValue
	}

	if request.GetStatus() != "" {
		statusValue := request.GetStatus()
		filters.Status = &statusValue
	}

	if request.GetDateFrom() != nil {
		dateFrom := request.GetDateFrom().AsTime()
		filters.DateFrom = &dateFrom
	}

	if request.GetDateTo() != nil {
		dateTo := request.GetDateTo().AsTime()
		filters.DateTo = &dateTo
	}

	return filters
}

func TransactionToPb(transaction model.Transaction) *transactionPb.TransactionDetails {
	return &transactionPb.TransactionDetails{
		Transaction: &transactionPb.Transaction{
			Id:        strconv.FormatUint(transaction.ID, 10),
			Type:      transaction.Type,
			Status:    transaction.Status,
			CreatedAt: timestamppb.New(transaction.CreatedAt),
			UpdatedAt: timestamppb.New(transaction.UpdatedAt),
		},
	}
}

func TransactionsToPb(transactions []model.Transaction) []*transactionPb.TransactionDetails {
	pbs := make([]*transactionPb.TransactionDetails, len(transactions))

	for i, transaction := range transactions {
		pbs[i] = TransactionToPb(transaction)
	}

	return pbs
}
