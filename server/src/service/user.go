package service

import (
	"context"
	"unicode"

	"gopher-bank/src/dto"
	"gopher-bank/src/model"
	"gopher-bank/src/shared"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	UserRepo UserRepository
	Cost     int
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{
		UserRepo: repo,
		Cost:     bcrypt.DefaultCost,
	}
}

func (s *UserService) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		s.Cost,
	)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

func (s *UserService) ValidatePassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword(
		[]byte(hash),
		[]byte(password),
	)

	return err == nil
}

func (s *UserService) CreateUser(form dto.UserForm) (*model.User, error) {
	var user *model.User
	var err error

	if form.Role == model.RoleClient {
		user, err = s.UserRepo.CreateUser(form.Email, form.FirstName, form.LastName, form.Role, false)
	} else {
		user, err = s.UserRepo.CreateUser(form.Email, form.FirstName, form.LastName, form.Role, true)
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) UpdatePassword(ctx context.Context, form dto.UpdatePasswordForm) error {
	user, ok := shared.UserFromContext(ctx)
	if !ok {
		return shared.ErrUnauthorized
	}

	if !s.ValidatePassword(form.OldPassword, user.PasswordHash) {
		return shared.ErrInvalidCredentials
	}

	if len(form.NewPassword) < 8 {
		return shared.ErrInvalidPassword
	}

	for _, c := range form.NewPassword {
		if c == ' ' {
			return shared.ErrInvalidPassword
		}
	}

	hasLetter := false
	hasNumber := false
	for _, c := range form.NewPassword {
		if unicode.IsLetter(c) {
			hasLetter = true
		}
		if unicode.IsDigit(c) {
			hasNumber = true
		}
	}
	if !hasLetter || !hasNumber {
		return shared.ErrInvalidPassword
	}

	hash, err := s.HashPassword(form.NewPassword)
	if err != nil {
		return err
	}

	return s.UserRepo.UpdatePassword(user.Email, hash)
}

func (s *UserService) Authenticate(email, password string) (*model.User, error) {
	user, err := s.UserRepo.GetUserByEmail(email)
	if err != nil {
		return nil, err
	}

	if !user.Active {
		return nil, shared.ErrUserInactive
	}

	if !s.ValidatePassword(password, user.PasswordHash) {
		return nil, shared.ErrInvalidCredentials
	}

	return user, nil
}
