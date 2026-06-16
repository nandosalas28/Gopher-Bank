package dto

import (
	"strings"
	"time"

	"gopher-bank/src/model"
	"gopher-bank/src/shared"
)

const MaxTransactionAmount int64 = 1_000_000_000_00 // 1 billion dollars in cents

type DepositForm struct {
	AccountNumber string `json:"accountNumber"`
	Amount        int64  `json:"amount"`
}

type WithdrawalForm struct {
	AccountNumber string `json:"accountNumber"`
	Amount        int64  `json:"amount"`
}

type WireTransferForm struct {
	FromAccount string `json:"fromAccount"`
	ToAccount   string `json:"toAccount"`
	Amount      int64  `json:"amount"`
	Reference   string `json:"reference"`
}

type TransactionDTO struct {
	ID            uint64                `json:"id"`
	AccountID     uint64                `json:"accountId"`
	Type          model.TransactionType `json:"type"`
	Amount        int64                 `json:"amount"`
	BalanceAfter  int64                 `json:"balanceAfter"`
	BalanceBefore int64                 `json:"balanceBefore"`
	CreatedAt     time.Time             `json:"createdAt"`
}

type TransactionFilter struct {
	Page          int                   `json:"page"`
	PageSize      int                   `json:"pageSize"`
	Email         string                `json:"email"`
	AccountNumber string                `json:"accountNumber"`
	Type          model.TransactionType `json:"type"`
	Status        model.TransferStatus  `json:"status"`
	Channel       model.TransferChannel `json:"channel"`
}

func (d *DepositForm) Normalize() {
	d.AccountNumber = strings.TrimSpace(d.AccountNumber)
}

func (d *DepositForm) Validate() error {
	if d.Amount <= 0 {
		return shared.ErrInvalidAmount
	}

	if d.Amount > MaxTransactionAmount {
		return shared.ErrAmountTooLarge
	}

	return nil
}

func (w *WithdrawalForm) Normalize() {
	w.AccountNumber = strings.TrimSpace(w.AccountNumber)
}

func (w *WithdrawalForm) Validate() error {
	if w.Amount <= 0 {
		return shared.ErrInvalidAmount
	}

	if w.Amount > MaxTransactionAmount {
		return shared.ErrAmountTooLarge
	}

	return nil
}

func (t *WireTransferForm) Normalize() {
	t.FromAccount = strings.TrimSpace(t.FromAccount)
	t.ToAccount = strings.TrimSpace(t.ToAccount)
}

func (t *WireTransferForm) Validate() map[string]string {
	errors := make(map[string]string)

	if t.Amount <= 0 {
		errors["amount"] = shared.ErrInvalidAmount.Error()
	}

	if t.Amount > MaxTransactionAmount {
		errors["amount"] = shared.ErrAmountTooLarge.Error()
	}

	if t.FromAccount == t.ToAccount {
		errors["fromAccount"] = shared.ErrSameAccountTransfer.Error()
	}

	return errors
}
