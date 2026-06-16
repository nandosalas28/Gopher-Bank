package controller

import (
	"gopher-bank/src/dto"
	"gopher-bank/src/service"
	"gopher-bank/src/shared"
	"net/http"
	"strconv"
)

// handlers de las peticiones relacionadas con los tokens .
// POST para crear un nuevo token de congelacion . y devuelve el token creado o un error si ocurre alguno.
func NewCreateFreezeTokenHandler(
	freezeTokenService *service.AccountFreezeTokenService,
) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		freezeToken, err := freezeTokenService.CreateToken(
			r.Context(),
		)

		if err != nil {
			shared.WriteServerError(r.Context(), w, err.Error())
			return
		}

		response := dto.FreezeTokenDTO{
			ID:        freezeToken.ID,
			Token:     freezeToken.Token,
			Active:    freezeToken.Active,
			CreatedAt: freezeToken.CreatedAt,
			RevokedAt: freezeToken.RevokedAt,
		}

		shared.WriteJSON(
			r.Context(),
			w,
			http.StatusCreated,
			response,
		)
	}
}

// GET para obtener todos los tokens, devuelve una lista de tokens o un error igual.
func NewFreezeTokensHandler(
	freezeTokenService *service.AccountFreezeTokenService,
) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		freezeTokens, err := freezeTokenService.GetAllTokens(
			r.Context(),
		)

		if err != nil {
			shared.WriteServerError(r.Context(), w, err.Error())
			return
		}

		response := make([]dto.FreezeTokenDTO, len(freezeTokens))

		for i, token := range freezeTokens {

			response[i] = dto.FreezeTokenDTO{
				ID:        token.ID,
				Token:     token.Token,
				Active:    token.Active,
				CreatedAt: token.CreatedAt,
				RevokedAt: token.RevokedAt,
			}
		}

		shared.WriteJSON(
			r.Context(),
			w,
			http.StatusOK,
			map[string]interface{}{
				"freezeTokens": response,
			},
		)
	}
}

// POST para revocar un token, recibe el id del token a revocar en la ruta, devuelve el token actualizado o un error si ocurre alguno.
func NewRevokeFreezeTokenHandler(
	freezeTokenService *service.AccountFreezeTokenService,
) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		idStr := r.PathValue("id")

		id, err := strconv.ParseUint(
			idStr,
			10,
			64,
		)

		if err != nil {
			shared.WriteServerError(r.Context(), w, err.Error())
			return
		}

		_, err = freezeTokenService.RevokeToken(

			r.Context(),
			id,
		)

		if err != nil {
			shared.WriteServerError(r.Context(), w, err.Error())
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
