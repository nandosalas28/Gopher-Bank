package service

import (
	"context"

	"gopher-bank/src/model"
	"gopher-bank/src/shared"
)

type AccountService struct {
	AccountRepo AccountRepository
	UserRepo    UserRepository
}

func NewAccountService(accountRepo AccountRepository, userRepo UserRepository) *AccountService {
	return &AccountService{
		AccountRepo: accountRepo,
		UserRepo:    userRepo,
	}
}

func (s *AccountService) GetAccountsByUserID(ctx context.Context) ([]model.Account, error) {
	user, ok := shared.UserFromContext(ctx)

	if !ok {
		return nil, shared.ErrUnauthorized
	}

	return s.AccountRepo.GetAccountsByUserID(ctx, user.ID)
}

func (s *AccountService) GetClientWithAccounts(ctx context.Context, email string) (*model.User, []model.Account, error) {
	client, err := s.UserRepo.GetUserByEmail(email)
	if err != nil {
		return nil, nil, err
	}

	accounts, err := s.AccountRepo.GetAccountsByUserID(ctx, client.ID)
	if err != nil {
		return nil, nil, err
	}

	return client, accounts, nil
}
