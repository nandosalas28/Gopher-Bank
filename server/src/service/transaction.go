package service

import (
	"context"

	"gopher-bank/src/dto"
	"gopher-bank/src/model"
	"gopher-bank/src/shared"
)

type TransactionService struct {
	UserRepo        UserRepository
	AccountRepo     AccountRepository
	TransactionRepo TransactionRepository
}

func NewTransactionService(userRepo UserRepository, accountRepo AccountRepository, transactionRepo TransactionRepository) *TransactionService {
	return &TransactionService{
		UserRepo:        userRepo,
		AccountRepo:     accountRepo,
		TransactionRepo: transactionRepo,
	}
}

func (s *TransactionService) CreateDepositTransfer(ctx context.Context, form dto.DepositForm) (*model.Transfer, error) {
	// This operation uses an internal account (BANK_RESERVE) as the source of funds

	// Pre validation
	// - account exists
	// - amount > 0

	if form.Amount <= 0 {
		return nil, shared.ErrInvalidAmount
	}

	account, err := s.AccountRepo.GetByAccountNumber(ctx, form.AccountNumber)
	if err != nil {
		return nil, err
	}

	internalAccount, err := s.AccountRepo.GetByAccountNumber(ctx, "BANK_RESERVE")
	if err != nil {
		return nil, err
	}

	// Create PENDING transfer

	createdBy, ok := shared.UserFromContext(ctx)

	if !ok {
		return nil, shared.ErrUnauthorized
	}

	transfer, err := s.TransactionRepo.CreateTransfer(
		ctx,
		internalAccount.ID,
		account.ID,
		form.Amount,
		nil,
		model.ChannelBranch,
		createdBy.ID,
	)
	if err != nil {
		return nil, err
	}

	return transfer, nil
}

func (s *TransactionService) CreateWithdrawalTransfer(ctx context.Context, form dto.WithdrawalForm) (*model.Transfer, error) {
	// This operation uses an internal account (BANK_RESERVE) as the destination of funds

	// Pre validation
	// - account exists
	// - amount > 0

	if form.Amount <= 0 {
		return nil, shared.ErrInvalidAmount
	}

	account, err := s.AccountRepo.GetByAccountNumber(ctx, form.AccountNumber)
	if err != nil {
		return nil, err
	}

	internalAccount, err := s.AccountRepo.GetByAccountNumber(ctx, "BANK_RESERVE")
	if err != nil {
		return nil, err
	}

	// Create PENDING transfer

	createdBy, ok := shared.UserFromContext(ctx)

	if !ok {
		return nil, shared.ErrUnauthorized
	}

	transfer, err := s.TransactionRepo.CreateTransfer(
		ctx,
		account.ID,
		internalAccount.ID,
		form.Amount,
		nil,
		model.ChannelBranch,
		createdBy.ID,
	)
	if err != nil {
		return nil, err
	}

	return transfer, nil
}

func (s *TransactionService) CreateWireTransfer(ctx context.Context, form dto.WireTransferForm) (*model.Transfer, error) {
	if form.FromAccount == form.ToAccount {
		return nil, shared.ErrSameAccountTransfer
	}

	if form.Amount <= 0 {
		return nil, shared.ErrInvalidAmount
	}

	fromAccount, err := s.AccountRepo.GetByAccountNumber(ctx, form.FromAccount)
	if err != nil {
		return nil, err
	}

	channel := shared.ChannelFromContext(ctx)

	if channel == "" {
		return nil, shared.ErrInvalidChannel
	}

	if model.TransferChannel(channel) == model.ChannelMobile || model.TransferChannel(channel) == model.ChannelWeb {
		user, ok := shared.UserFromContext(ctx)

		if !ok {
			return nil, shared.ErrUnauthorized
		}

		if fromAccount.UserID != user.ID {
			return nil, shared.ErrUnauthorized
		}

	}

	toAccount, err := s.AccountRepo.GetByAccountNumber(ctx, form.ToAccount)
	if err != nil {
		return nil, err
	}

	// Create PENDING transfer

	createdBy, ok := shared.UserFromContext(ctx)

	if !ok {
		return nil, shared.ErrUnauthorized
	}

	channel = shared.ChannelFromContext(ctx)

	if !ok {
		return nil, shared.ErrInvalidChannel
	}

	transfer, err := s.TransactionRepo.CreateTransfer(
		ctx,
		fromAccount.ID,
		toAccount.ID,
		form.Amount,
		&form.Reference,
		model.TransferChannel(channel),
		createdBy.ID,
	)
	if err != nil {
		return nil, err
	}

	return transfer, nil
}

func (s *TransactionService) GetRecentTransactionsFromUser(ctx context.Context, userID uint64, limit int) ([]model.Transaction, error) {
	transactions, err := s.TransactionRepo.GetRecentTransactionsByUserID(ctx, userID, limit)
	if err != nil {
		return nil, err
	}

	return transactions, nil
}

func (s *TransactionService) GetTransactionsByAccountID(ctx context.Context, accountID uint64, limit int, cursor int) ([]model.Transaction, error) {
	// validate that the account belongs to the user

	user, ok := shared.UserFromContext(ctx)
	if !ok {
		return nil, shared.ErrUnauthorized
	}

	account, err := s.AccountRepo.GetAccountByID(ctx, accountID)
	if err != nil {
		return nil, err
	}

	if account.UserID != user.ID {
		return nil, shared.ErrUnauthorized
	}

	transactions, err := s.TransactionRepo.GetTransactionsByAccountID(ctx, accountID, limit, cursor)
	if err != nil {
		return nil, err
	}

	return transactions, nil
}

func (s *TransactionService) GetMovements(ctx context.Context, filters dto.TransactionFilter) ([]model.Transaction, error) {
	if filters.Page <= 0 {
		filters.Page = 1
	}
	if filters.PageSize <= 0 || filters.PageSize > 50 {
		filters.PageSize = 20
	}

	return s.TransactionRepo.GetMovements(ctx, filters)
}
