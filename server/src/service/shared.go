package service

import (
	"context"

	"gopher-bank/src/dto"
	"gopher-bank/src/model"
)

type UserRepository interface {
	CreateUser(email string, firstName string, lastName string, role model.UserRole, active bool) (*model.User, error)
	UpdatePassword(email string, newPassword string) error
	GetUserByEmail(email string) (*model.User, error)
}

type AccountRepository interface {
	GetByAccountNumber(ctx context.Context, accountNumber string) (*model.Account, error)
	GetAccountsByUserID(ctx context.Context, userID uint64) ([]model.Account, error)
	GetAccountByID(ctx context.Context, accountID uint64) (*model.Account, error)
}

type TransactionRepository interface {
	CreateTransfer(ctx context.Context, fromAccountID uint64, toAccountID uint64, amount int64, reference *string, channel model.TransferChannel, createdBy uint64) (*model.Transfer, error)
	GetRecentTransactionsByUserID(ctx context.Context, userID uint64, limit int) ([]model.Transaction, error)
	GetTransactionsByAccountID(ctx context.Context, accountID uint64, limit int, cursor int) ([]model.Transaction, error)
	GetMovements(ctx context.Context, filters dto.TransactionFilter) ([]model.Transaction, error)
}
type FreezeTokenRepository interface {
	Create(ctx context.Context, token string) (*model.FreezeToken, error)
	GetAll(ctx context.Context) ([]model.FreezeToken, error)
	GetByID(ctx context.Context, id uint64) (*model.FreezeToken, error)
	Save(ctx context.Context, freezeToken *model.FreezeToken) error
	GetByToken(ctx context.Context, token string) (*model.FreezeToken, error)
}

type AccountFreezeRepository interface {
	GetAccountByID(ctx context.Context, id uint64) (*model.Account, error)
	SaveAccount(ctx context.Context, account *model.Account) error
	CreateFreezeRecord(ctx context.Context, accountID uint64, tokenID uint64, justification string) (*model.FreezeRecord, error)
}
