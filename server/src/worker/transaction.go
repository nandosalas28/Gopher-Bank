package worker

import (
	"context"
	"gopher-bank/src/model"
	"gopher-bank/src/shared"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TransactionWorker struct {
	db    *gorm.DB
	batch int
	sleep time.Duration
}

func NewTransactionWorker(db *gorm.DB) *TransactionWorker {
	return &TransactionWorker{
		db:    db,
		batch: 10,
		sleep: 1 * time.Second,
	}
}

func (w *TransactionWorker) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		transfers, err := w.RetrieveBatch(ctx)

		if err != nil {
			time.Sleep(w.sleep)
			continue
		}

		if len(transfers) == 0 {
			time.Sleep(w.sleep)
			continue
		}

		for _, transfer := range transfers {
			err := w.ProcessTransaction(ctx, transfer)
			if err != nil {
				continue
			}
		}

	}
}

func (w *TransactionWorker) RetrieveBatch(ctx context.Context) ([]model.Transfer, error) {
	var transfers []model.Transfer

	err := w.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		// Select batch of pending transactions with locking
		err := tx.
			Clauses(clause.Locking{
				Strength: "UPDATE",
				Options:  "SKIP LOCKED",
			}).
			Where("status = ?", "PENDING").
			Order("created_at ASC").
			Limit(10).
			Find(&transfers).Error

		if err != nil {
			return err
		}

		if len(transfers) == 0 {
			return nil
		}

		// Collect IDs to update status
		ids := make([]uint64, 0, len(transfers))
		for _, t := range transfers {
			ids = append(ids, t.ID)
		}

		// Update status to "PROCESSING"
		err = tx.Model(&model.Transfer{}).
			Where("id IN ?", ids).
			Updates(map[string]interface{}{
				"status": "PROCESSING",
			}).Error

		if err != nil {
			return err
		}

		return nil
	})

	return transfers, err
}

func FailTransfer(tx *gorm.DB, transferID uint64, message string) error {

	return tx.Model(&model.Transfer{}).
		Where("id = ?", transferID).
		Updates(map[string]interface{}{
			"status":         "FAILED",
			"status_message": message,
		}).Error
}

func FailTransferWithRollback(tx *gorm.DB, transferID uint64, message string) error {

	if rbErr := tx.RollbackTo("sp").Error; rbErr != nil {
		return rbErr
	}

	return tx.Model(&model.Transfer{}).
		Where("id = ?", transferID).
		Updates(map[string]interface{}{
			"status":         "FAILED",
			"status_message": message,
		}).Error
}

func (w *TransactionWorker) ProcessTransaction(ctx context.Context, transfer model.Transfer) error {
	return w.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		transferRecord := model.Transfer{}
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", transfer.ID).
			First(&transferRecord).Error

		if err != nil {
			return shared.ErrTransferNotFound
		}

		if transferRecord.Status != "PROCESSING" {
			return FailTransfer(tx, transfer.ID, "Transfer is not in processing state")
		}

		if transferRecord.FromAccountID == transferRecord.ToAccountID {
			return FailTransfer(tx, transfer.ID, "Cannot transfer to the same account")
		}

		if transferRecord.Amount <= 0 {
			return FailTransfer(tx, transfer.ID, "Amount must be greater than zero")
		}

		fromAccount := model.Account{}
		err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", transferRecord.FromAccountID).
			First(&fromAccount).Error

		if err != nil {
			return FailTransfer(tx, transferRecord.ID, "From account not found")
		}

		if fromAccount.Status != "ACTIVE" {
			return FailTransfer(tx, transferRecord.ID, "From account is not active")
		}

		if fromAccount.AccountNumber != "BANK_RESERVE" {
			if fromAccount.Balance < transferRecord.Amount {
				return FailTransfer(tx, transferRecord.ID, "Insufficient balance in from account")
			}
		}

		toAccount := model.Account{}
		err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", transferRecord.ToAccountID).
			First(&toAccount).Error

		if err != nil {
			return FailTransfer(tx, transferRecord.ID, "To account not found")
		}

		if toAccount.Status != "ACTIVE" && toAccount.Status != "BLOCKED" {
			return FailTransfer(tx, transferRecord.ID, "To account is not active")
		}

		if err := tx.SavePoint("sp").Error; err != nil {
			return err
		}

		if fromAccount.AccountNumber != "BANK_RESERVE" {
			newFromBalance := fromAccount.Balance - transferRecord.Amount
			err = tx.Model(&model.Account{}).
				Where("id = ?", fromAccount.ID).
				Update("balance", newFromBalance).Error

			if err != nil {
				return FailTransfer(tx, transferRecord.ID, "Failed to update from account balance")
			}
		}

		if toAccount.AccountNumber != "BANK_RESERVE" {
			newToBalance := toAccount.Balance + transferRecord.Amount
			err = tx.Model(&model.Account{}).
				Where("id = ?", toAccount.ID).
				Update("balance", newToBalance).Error

			if err != nil {
				return FailTransfer(tx, transferRecord.ID, "Failed to update to account balance")
			}
		}

		if fromAccount.AccountNumber == "BANK_RESERVE" {
			err = tx.Create(&model.Transaction{
				AccountID:     toAccount.ID,
				TransferID:    &transferRecord.ID,
				Type:          model.TransactionDeposit,
				Amount:        transferRecord.Amount,
				BalanceBefore: toAccount.Balance,
				BalanceAfter:  toAccount.Balance + transferRecord.Amount,
			}).Error

			if err != nil {
				return FailTransferWithRollback(tx, transferRecord.ID, "Failed to create transaction record for to account")
			}

		} else if toAccount.AccountNumber == "BANK_RESERVE" {
			err = tx.Create(&model.Transaction{
				AccountID:     fromAccount.ID,
				TransferID:    &transferRecord.ID,
				Type:          model.TransactionWithdrawal,
				Amount:        transferRecord.Amount,
				BalanceBefore: fromAccount.Balance,
				BalanceAfter:  fromAccount.Balance - transferRecord.Amount,
			}).Error

			if err != nil {
				return FailTransferWithRollback(tx, transferRecord.ID, "Failed to create transaction record for from account")
			}

		} else {
			err = tx.Create(&model.Transaction{
				AccountID:     fromAccount.ID,
				TransferID:    &transferRecord.ID,
				Type:          model.TransactionTransferOut,
				Amount:        transferRecord.Amount,
				BalanceBefore: fromAccount.Balance,
				BalanceAfter:  fromAccount.Balance - transferRecord.Amount,
			}).Error

			if err != nil {
				return FailTransferWithRollback(tx, transferRecord.ID, "Failed to create transaction record for from account")
			}

			err = tx.Create(&model.Transaction{
				AccountID:     toAccount.ID,
				TransferID:    &transferRecord.ID,
				Type:          model.TransactionTransferIn,
				Amount:        transferRecord.Amount,
				BalanceBefore: toAccount.Balance,
				BalanceAfter:  toAccount.Balance + transferRecord.Amount,
			}).Error

			if err != nil {
				return FailTransferWithRollback(tx, transferRecord.ID, "Failed to create transaction record for to account")
			}
		}

		err = tx.Model(&model.Transfer{}).
			Where("id = ?", transferRecord.ID).
			Updates(map[string]interface{}{
				"status": "COMPLETED",
			}).Error

		if err != nil {
			return FailTransferWithRollback(tx, transferRecord.ID, "Failed to update transfer status to completed")
		}

		return nil
	})
}
