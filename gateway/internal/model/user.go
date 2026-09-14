package model

import "time"

type User struct {
	ID         uint64
	Login      string
	Email      string
	Phone      string
	FirstName  string
	LastName   string
	MiddleName string
	Age        uint32
	Balance    float32
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type CreateUser struct {
	Login      string
	Email      string
	Password   string
	Phone      string
	FirstName  string
	LastName   string
	MiddleName string
	Age        uint32
}

type UpdateUser struct {
	Email      string
	Phone      string
	FirstName  string
	LastName   string
	MiddleName string
	Age        uint32
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

type Transaction struct {
	ID          uint64
	UserID      uint64
	Amount      int64
	Currency    string
	Type        string
	Status      string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type CreateTransaction struct {
	UserID      uint64
	Amount      int64
	Currency    string
	Type        string
	Description string
}

type UpdateTransaction struct {
	Status      string
	Description string
}

type TransactionFilters struct {
	Type       *string
	Status     *string
	DateFrom   *time.Time
	DateTo     *time.Time
	AmountFrom *int64
	AmountTo   *int64
	Currency   *string
}
