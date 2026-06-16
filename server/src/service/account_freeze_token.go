package service

import (
	"context"
	"crypto/rand"
	"gopher-bank/src/model"
	"time"
)

//puse este servicio para manejar la logica de los tokens de concelacion,
// el campo freezeTokenRepo es una interfaz para interactuar con el de tokens de congelacion,ademas para las prueba

// esta linea es la que definimos los valores que se van a usar para generar el token de congelacio , si se me paso algun simbolo o algo me dices porfa?
const freezeTokenCharset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

type AccountFreezeTokenService struct {
	FreezeTokenRepo FreezeTokenRepository
}

// La función constructora recibe la interfaz.
func NewAccountFreezeTokenService(
	freezeTokenRepo FreezeTokenRepository,
) *AccountFreezeTokenService {
	return &AccountFreezeTokenService{
		FreezeTokenRepo: freezeTokenRepo,
	}
}

// este es el metodo del struct de arriba es la que va a crear el nuevo token .
// devuelve el puntero de FreezeToken o un error si ocurre alguno.
func (s *AccountFreezeTokenService) CreateToken(
	ctx context.Context,
) (*model.FreezeToken, error) {

	token, err := generateFreezeToken(64)
	if err != nil {
		return nil, err
	}

	return s.FreezeTokenRepo.Create(
		ctx,
		token,
	)
}

// esta funcion es la que nos sirve para traer los tokens todos la lista de tokens
func (s *AccountFreezeTokenService) GetAllTokens(
	ctx context.Context,
) ([]model.FreezeToken, error) {

	return s.FreezeTokenRepo.GetAll(ctx)
}

// esta es la funcion que va a reescribir , para revocar el token .estamos cambiando a false y la hora como me pediste fer
func (s *AccountFreezeTokenService) RevokeToken(
	ctx context.Context,
	id uint64,
) (*model.FreezeToken, error) {

	freezeToken, err := s.FreezeTokenRepo.GetByID(
		ctx,
		id,
	)

	if err != nil {
		return nil, err
	}

	now := time.Now()

	freezeToken.Active = false
	freezeToken.RevokedAt = &now

	//si ocurre un error al guardar el token actualizado, se devuelve el error
	if err := s.FreezeTokenRepo.Save(
		ctx,
		freezeToken,
	); err != nil {
		return nil, err
	}

	return freezeToken, nil
}

// generar el token y le dice que sea del tamaño de "freezeTokenCharset" cierto ?
func generateFreezeToken(length int) (string, error) {

	bytes := make([]byte, length)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	for i := range bytes {
		bytes[i] = freezeTokenCharset[int(bytes[i])%len(freezeTokenCharset)]
	}

	return string(bytes), nil
}
