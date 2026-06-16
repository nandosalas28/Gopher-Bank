package repository

import (
	"context"

	"gopher-bank/src/model"

	"gorm.io/gorm"
)

type AccountRepository struct {
	db *gorm.DB
}

func NewAccountRepository(db *gorm.DB) *AccountRepository {
	return &AccountRepository{
		db: db,
	}
}

func (r *AccountRepository) GetByAccountNumber(ctx context.Context, accountNumber string) (*model.Account, error) {
	var account model.Account

	result := r.db.WithContext(ctx).Where("account_number = ?", accountNumber).First(&account)
	if result.Error != nil {
		return nil, result.Error
	}

	return &account, nil
}

func (r *AccountRepository) GetAccountsByUserID(ctx context.Context, userID uint64) ([]model.Account, error) {
	var accounts []model.Account

	result := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("id DESC").Find(&accounts)
	if result.Error != nil {
		return nil, result.Error
	}

	return accounts, nil
}

func (r *AccountRepository) GetAccountByID(ctx context.Context, accountID uint64) (*model.Account, error) {
	var account model.Account

	result := r.db.WithContext(ctx).Where("id = ?", accountID).First(&account)
	if result.Error != nil {
		return nil, result.Error
	}

	return &account, nil
}

func (r *AccountRepository) SaveAccount(ctx context.Context, account *model.Account) error {
	return r.db.WithContext(ctx).Save(account).Error
}

func (r *AccountRepository) CreateFreezeRecord(ctx context.Context, accountID uint64, tokenID uint64, justification string) (*model.FreezeRecord, error) {
	record := &model.FreezeRecord{
		AccountID:     accountID,
		TokenID:       tokenID,
		Justification: justification,
	}

	result := r.db.WithContext(ctx).Create(record)
	if result.Error != nil {
		return nil, result.Error
	}

	return record, nil
}
