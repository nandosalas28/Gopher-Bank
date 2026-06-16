package controller

import (
	"encoding/json"
	"net/http"

	"gopher-bank/src/dto"
	"gopher-bank/src/service"
	"gopher-bank/src/shared"
)

func NewLoginHandler(userService *service.UserService, jwtService *service.JWTService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var form dto.LoginForm
		if err := json.NewDecoder(r.Body).Decode(&form); err != nil {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, "Invalid JSON body")
			return
		}

		user, err := userService.Authenticate(form.Email, form.Password)
		if err != nil {
			shared.WriteError(r.Context(), w, http.StatusUnauthorized, "Invalid email or password")
			return
		}

		token, err := jwtService.GenerateToken(*user)
		if err != nil {
			shared.WriteServerError(r.Context(), w, err.Error())
			return
		}

		response := map[string]string{"accessToken": token}
		shared.WriteJSON(r.Context(), w, http.StatusOK, response)
	}
}

func NewChangePasswordHandler(userService *service.UserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, ok := shared.UserFromContext(r.Context())
		if !ok {
			shared.WriteError(r.Context(), w, http.StatusUnauthorized, "unauthorized")
			return
		}

		var form dto.UpdatePasswordForm
		if err := json.NewDecoder(r.Body).Decode(&form); err != nil {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, "Invalid JSON body")
			return
		}

		if form.OldPassword == "" || form.NewPassword == "" {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, "oldPassword and newPassword are required")
			return
		}

		if err := userService.UpdatePassword(r.Context(), form); err != nil {
			if err == shared.ErrInvalidCredentials {
				shared.WriteError(r.Context(), w, http.StatusUnauthorized, "old password is incorrect")
				return
			}
			if err == shared.ErrInvalidPassword {
				shared.WriteError(r.Context(), w, http.StatusBadRequest, err.Error())
				return
			}
			shared.WriteServerError(r.Context(), w, err.Error())
			return
		}

		shared.WriteJSON(r.Context(), w, http.StatusOK, map[string]string{
			"message": "password updated successfully",
		})
	}
}
