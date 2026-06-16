package model

import "time"

type AccountStatus string

const (
	AccountActive  AccountStatus = "ACTIVE"
	AccountBlocked AccountStatus = "BLOCKED"
	AccountFrozen  AccountStatus = "FROZEN"
	AccountClosed  AccountStatus = "CLOSED"
)

type AccountType string

const (
	AccountChecking         AccountType = "CHECKING"
	AccountCheckingExternal AccountType = "CHECKING_EXTERNAL"
	AccountInternal         AccountType = "INTERNAL"
)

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
