package service

import (
	"context"
	"errors"

	"gopher-bank/src/model"
	"gopher-bank/src/shared"
)

var ErrInvalidFreezeToken = errors.New("freeze token is invalid or inactive")

type AccountFreezeService struct {
	AccountRepo     AccountFreezeRepository
	FreezeTokenRepo FreezeTokenRepository
}

func NewAccountFreezeService(
	accountRepo AccountFreezeRepository,
	freezeTokenRepo FreezeTokenRepository,
) *AccountFreezeService {
	return &AccountFreezeService{
		AccountRepo:     accountRepo,
		FreezeTokenRepo: freezeTokenRepo,
	}
}

func (s *AccountFreezeService) FreezeAccount(ctx context.Context, accountID uint64, token string, justification string) error {
	freezeToken, err := s.FreezeTokenRepo.GetByToken(ctx, token)
	if err != nil {
		return ErrInvalidFreezeToken
	}

	if !freezeToken.Active {
		return ErrInvalidFreezeToken
	}

	account, err := s.AccountRepo.GetAccountByID(ctx, accountID)
	if err != nil {
		return err
	}

	account.Status = model.AccountFrozen

	if err := s.AccountRepo.SaveAccount(ctx, account); err != nil {
		return err
	}

	_, err = s.AccountRepo.CreateFreezeRecord(ctx, accountID, freezeToken.ID, justification)
	return err
}

func (s *AccountFreezeService) UnfreezeAccount(ctx context.Context, accountID uint64, token string, isAdmin bool) error {
	account, err := s.AccountRepo.GetAccountByID(ctx, accountID)
	if err != nil {
		return err
	}

	if account.Status == model.AccountBlocked {
		return shared.ErrAccountBlocked
	}

	if account.Status != model.AccountFrozen {
		return shared.ErrAccountNotFrozen
	}

	if !isAdmin {
		freezeToken, err := s.FreezeTokenRepo.GetByToken(ctx, token)
		if err != nil || !freezeToken.Active {
			return shared.ErrInvalidFreezeToken
		}
	}

	account.Status = model.AccountActive
	return s.AccountRepo.SaveAccount(ctx, account)
}
