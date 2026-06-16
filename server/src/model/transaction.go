package model

import "time"

type TransactionType string
type TransferStatus string
type TransferChannel string

const (
	TransactionTransferOut TransactionType = "TRANSFER_OUT"
	TransactionTransferIn  TransactionType = "TRANSFER_IN"
	TransactionDeposit     TransactionType = "DEPOSIT"
	TransactionWithdrawal  TransactionType = "WITHDRAWAL"
)

const (
	TransferPending    TransferStatus = "PENDING"
	TransferProcessing TransferStatus = "PROCESSING"
	TransferCompleted  TransferStatus = "COMPLETED"
	TransferFailed     TransferStatus = "FAILED"
)

const (
	ChannelWeb    TransferChannel = "WEB"
	ChannelMobile TransferChannel = "MOBILE"
	ChannelBranch TransferChannel = "BRANCH"
)

type Transaction struct {
	ID            uint64 `gorm:"primaryKey"`
	AccountID     uint64 `gorm:"not null"`
	TransferID    *uint64
	Type          TransactionType `gorm:"size:20;not null"`
	Amount        int64           `gorm:"not null"`
	BalanceBefore int64           `gorm:"not null"`
	BalanceAfter  int64           `gorm:"not null"`
	CreatedAt     time.Time       `gorm:"not null;default:now()"`

	Account  Account   `gorm:"foreignKey:AccountID"`
	Transfer *Transfer `gorm:"foreignKey:TransferID"`
}

type Transfer struct {
	ID            uint64          `gorm:"primaryKey"`
	FromAccountID uint64          `gorm:"not null"`
	ToAccountID   uint64          `gorm:"not null"`
	Amount        int64           `gorm:"not null"`
	Reference     *string         `gorm:"size:500"`
	Status        TransferStatus  `gorm:"size:20;not null;index"`
	StatusMessage *string         `gorm:"size:500"`
	CreatedAt     time.Time       `gorm:"not null;default:now();index"`
	Channel       TransferChannel `gorm:"size:20;not null"`
	CreatedById   uint64          `gorm:"not null"`

	SourceAccount Account `gorm:"foreignKey:FromAccountID"`
	TargetAccount Account `gorm:"foreignKey:ToAccountID"`
	CreatedBy     User    `gorm:"foreignKey:CreatedByID"`

	Transactions []Transaction `gorm:"foreignKey:TransferID"`
}
