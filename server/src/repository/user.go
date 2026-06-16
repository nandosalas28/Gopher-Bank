package repository

import (
	"gopher-bank/src/model"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) CreateUser(email string, firstName string, lastName string, role model.UserRole, active bool) (*model.User, error) {
	user := &model.User{
		Email:     email,
		FirstName: firstName,
		LastName:  lastName,
		Role:      role,
		Active:    active,
	}

	if err := r.db.Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

func (r *UserRepository) UpdatePassword(email, hash string) error {
	var user model.User

	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return err
	}

	user.PasswordHash = hash

	if err := r.db.Save(&user).Error; err != nil {
		return err
	}

	return nil
}

func (r *UserRepository) GetUserByEmail(email string) (*model.User, error) {
	var user model.User

	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}
