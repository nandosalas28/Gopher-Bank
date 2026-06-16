package repository

import (
	"context"
	"time"

	"gopher-bank/src/model"

	"gorm.io/gorm"
)

// para manejar los tokens freeze, tiene un campo db que es una instancia de gorm.DB para interactuar con la base de datos,
type AccountFreezeTokenRepository struct {
	db *gorm.DB
}

func NewAccountFreezeTokenRepository(db *gorm.DB) *AccountFreezeTokenRepository {
	return &AccountFreezeTokenRepository{
		db: db,
	}
}

// este funcion creal un nuevo token de congelacion y devuelve el token cread o un error si ocurre alguno.
func (r *AccountFreezeTokenRepository) Create(
	ctx context.Context,
	token string,
) (*model.FreezeToken, error) {
	freezeToken := &model.FreezeToken{
		Token:     token,
		Active:    true,
		CreatedAt: time.Now(),
	}

	result := r.db.WithContext(ctx).Create(freezeToken)

	if result.Error != nil {
		return nil, result.Error
	}

	return freezeToken, nil
}

// esta funcion para obtener todos los tokens de congelacion de la base de datos, recibe un contexto, consulta la base de datos para obtener todos los registros de tokens de congelacion ordenados por id en orden descendente
// y devuelve una lista de tokens o un error si ocurre alguno.
func (r *AccountFreezeTokenRepository) GetAll(
	ctx context.Context,
) ([]model.FreezeToken, error) {
	var freezeTokens []model.FreezeToken

	result := r.db.WithContext(ctx).
		Order("id DESC").
		Find(&freezeTokens)

	if result.Error != nil {
		return nil, result.Error
	}

	return freezeTokens, nil
}

// esta funcion es para buscar por la primary key , los token antes de revocarlo, igual regresa error por si no encuentra el token o si occure otra cosa
func (r *AccountFreezeTokenRepository) GetByID(
	ctx context.Context,
	id uint64,
) (*model.FreezeToken, error) {
	var freezeToken model.FreezeToken

	result := r.db.WithContext(ctx).
		First(&freezeToken, id)

	if result.Error != nil {
		return nil, result.Error
	}

	return &freezeToken, nil
}

// este es el que actualiza active=false y revoked_at cuando se revoca el token, igual  devuelve un error si sale alguno.
func (r *AccountFreezeTokenRepository) Save(
	ctx context.Context,
	freezeToken *model.FreezeToken,
) error {
	result := r.db.WithContext(ctx).
		Save(freezeToken)

	return result.Error
}

func (r *AccountFreezeTokenRepository) GetByToken(ctx context.Context, token string) (*model.FreezeToken, error) {
	var freezeToken model.FreezeToken

	result := r.db.WithContext(ctx).
		Where("token = ? AND active = true", token).
		First(&freezeToken)

	if result.Error != nil {
		return nil, result.Error
	}

	return &freezeToken, nil
}
