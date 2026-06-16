package shared

import "errors"

var (
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrUserInactive        = errors.New("user is inactive")
	ErrInvalidAmount       = errors.New("amount must be greater than zero")
	ErrAmountTooLarge      = errors.New("amount exceeds maximum allowed")
	ErrSameAccountTransfer = errors.New("from and to accounts must be different")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrInvalidChannel      = errors.New("invalid channel for this operation")
	ErrInvalidEmail        = errors.New("invalid email")
	ErrInvalidName         = errors.New("first name and last name are required")
	ErrInvalidRole         = errors.New("invalid user role")
	ErrInvalidPassword     = errors.New("password must be at least 8 characters long and contain both letters and numbers")
	ErrAccountNotFrozen    = errors.New("account is not frozen")
	ErrAccountBlocked      = errors.New("account is blocked and cannot be unfrozen")
	ErrInvalidFreezeToken  = errors.New("freeze token is invalid or inactive")
	ErrTransferNotFound    = errors.New("transfer record not found")
)
