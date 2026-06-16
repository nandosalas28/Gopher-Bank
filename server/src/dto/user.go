package dto

import (
	"strings"

	"gopher-bank/src/model"
	"gopher-bank/src/shared"
)

type UserForm struct {
	Email     string         `json:"email"`
	FirstName string         `json:"firstName"`
	LastName  string         `json:"lastName"`
	Role      model.UserRole `json:"role"`
}

type UpdatePasswordForm struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}

type LoginForm struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (u *UserForm) Normalize() {
	u.Email = strings.TrimSpace(strings.ToLower(u.Email))
	u.FirstName = strings.TrimSpace(u.FirstName)
	u.LastName = strings.TrimSpace(u.LastName)
}

func (u *UserForm) Validate() error {
	if u.Email == "" {
		return shared.ErrInvalidEmail
	}
	if u.FirstName == "" || u.LastName == "" {
		return shared.ErrInvalidName
	}
	if u.Role == "" {
		return shared.ErrInvalidRole
	}
	return nil
}
