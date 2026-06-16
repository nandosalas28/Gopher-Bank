package repository

import (
	"context"

	"gopher-bank/src/dto"
	"gopher-bank/src/model"

	"gorm.io/gorm"
)

type TransactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{
		db: db,
	}
}

func (r *TransactionRepository) CreateTransfer(ctx context.Context, fromAccountID uint64, toAccountID uint64, amount int64, reference *string, channel model.TransferChannel, createdBy uint64) (*model.Transfer, error) {
	transfer := &model.Transfer{
		FromAccountID: fromAccountID,
		ToAccountID:   toAccountID,
		Amount:        amount,
		Reference:     reference,
		Status:        model.TransferPending,
		Channel:       channel,
		CreatedById:   createdBy,
	}

	result := r.db.WithContext(ctx).Create(transfer)
	if result.Error != nil {
		return nil, result.Error
	}

	return transfer, nil
}

func (r *TransactionRepository) GetRecentTransactionsByUserID(ctx context.Context, userID uint64, limit int) ([]model.Transaction, error) {
	var transactions []model.Transaction

	result := r.db.WithContext(ctx).Joins("JOIN accounts ON transactions.account_id = accounts.id").
		Where("accounts.user_id = ?", userID).
		Order("transactions.created_at DESC").
		Limit(limit).
		Find(&transactions)

	if result.Error != nil {
		return nil, result.Error
	}

	return transactions, nil
}

func (r *TransactionRepository) GetTransactionsByAccountID(ctx context.Context, accountID uint64, limit int, cursor int) ([]model.Transaction, error) {
	var transactions []model.Transaction

	query := r.db.WithContext(ctx).Where("account_id = ?", accountID)

	if cursor != 0 {
		query.Where("id < ?", cursor)
	}

	query.Order("created_at DESC").Limit(limit)

	result := query.Find(&transactions)

	if result.Error != nil {
		return nil, result.Error
	}

	return transactions, nil
}

func (r *TransactionRepository) GetMovements(ctx context.Context, filters dto.TransactionFilter) ([]model.Transaction, error) {
	var transactions []model.Transaction

	query := r.db.WithContext(ctx).
		Joins("JOIN accounts ON transactions.account_id = accounts.id").
		Joins("JOIN users ON accounts.user_id = users.id").
		Joins("LEFT JOIN transfers ON transactions.transfer_id = transfers.id")

	if filters.Email != "" {
		query = query.Where("users.email = ?", filters.Email)
	}
	if filters.AccountNumber != "" {
		query = query.Where("accounts.account_number = ?", filters.AccountNumber)
	}
	if filters.Type != "" {
		query = query.Where("transactions.type = ?", filters.Type)
	}
	if filters.Status != "" {
		query = query.Where("transfers.status = ?", filters.Status)
	}
	if filters.Channel != "" {
		query = query.Where("transfers.channel = ?", filters.Channel)
	}

	offset := (filters.Page - 1) * filters.PageSize

	result := query.
		Order("transactions.created_at DESC").
		Limit(filters.PageSize).
		Offset(offset).
		Find(&transactions)

	return transactions, result.Error
}
