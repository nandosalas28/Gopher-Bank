package main

import "time"

type UserRole string

type AccountStatus string
type AccountType string

type TransactionType string
type TransferStatus string
type TransferChannel string

const (
	RoleClient    UserRole = "CLIENT"
	RoleExecutive UserRole = "EXECUTIVE"
	RoleAdmin     UserRole = "ADMIN"
	RoleSystem    UserRole = "SYSTEM"
)

const (
	AccountActive  AccountStatus = "ACTIVE"
	AccountBlocked AccountStatus = "BLOCKED"
	AccountFrozen  AccountStatus = "FROZEN"
	AccountClosed  AccountStatus = "CLOSED"
)

const (
	AccountChecking         AccountType = "CHECKING"
	AccountCheckingExternal AccountType = "CHECKING_EXTERNAL"
	AccountInternal         AccountType = "INTERNAL"
)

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

type User struct {
	ID           uint64    `gorm:"primaryKey"`
	Email        string    `gorm:"size:255;uniqueIndex;not null"`
	FirstName    string    `gorm:"size:100;not null"`
	LastName     string    `gorm:"size:100;not null"`
	PasswordHash string    `gorm:"size:255;not null"`
	CreatedAt    time.Time `gorm:"not null;default:now()"`
	Active       bool      `gorm:"not null;default:true"`
	Role         UserRole  `gorm:"size:20;not null"`

	Accounts         []Account  `gorm:"foreignKey:UserID"`
	CreatedTransfers []Transfer `gorm:"foreignKey:CreatedByID"`
}

type Account struct {
	ID            uint64        `gorm:"primaryKey"`
	AccountNumber string        `gorm:"size:50;uniqueIndex;not null"`
	UserID        uint64        `gorm:"not null"`
	Balance       int64         `gorm:"not null;default:0"`
	Status        AccountStatus `gorm:"size:20;not null"`
	StatusMessage *string       `gorm:"size:500"`
	CreatedAt     time.Time     `gorm:"not null;default:now()"`
	Type          AccountType   `gorm:"size:20;not null"`

	User          User           `gorm:"foreignKey:UserID"`
	FreezeRecords []FreezeRecord `gorm:"foreignKey:AccountID"`
	Transactions  []Transaction  `gorm:"foreignKey:AccountID"`

	OutgoingTransfers []Transfer `gorm:"foreignKey:FromAccountID"`
	IncomingTransfers []Transfer `gorm:"foreignKey:ToAccountID"`
}

type FreezeToken struct {
	ID        uint64    `gorm:"primaryKey"`
	Token     string    `gorm:"size:255;uniqueIndex;not null"`
	Active    bool      `gorm:"not null;default:true"`
	CreatedAt time.Time `gorm:"not null;default:now()"`
	RevokedAt *time.Time

	FreezeRecords []FreezeRecord `gorm:"foreignKey:TokenID"`
}

type FreezeRecord struct {
	ID            uint64    `gorm:"primaryKey"`
	AccountID     uint64    `gorm:"not null"`
	TokenID       uint64    `gorm:"not null"`
	Justification string    `gorm:"type:text;not null"`
	CreatedAt     time.Time `gorm:"not null;default:now()"`
	UnfreezedAt   *time.Time

	Account Account     `gorm:"foreignKey:AccountID"`
	Token   FreezeToken `gorm:"foreignKey:TokenID"`
}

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
