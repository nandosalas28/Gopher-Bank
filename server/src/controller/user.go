package controller

import (
	"encoding/json"
	"net/http"

	"gopher-bank/src/dto"
	"gopher-bank/src/model"
	"gopher-bank/src/service"
	"gopher-bank/src/shared"
)

func NewCreateUserHandler(userService *service.UserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		caller, ok := shared.UserFromContext(r.Context())
		if !ok {
			shared.WriteError(r.Context(), w, http.StatusUnauthorized, "unauthorized")
			return
		}

		var form dto.UserForm

		if err := json.NewDecoder(r.Body).Decode(&form); err != nil {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, "Invalid JSON body")
			return
		}

		form.Normalize()

		if err := form.Validate(); err != nil {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, err.Error())
			return
		}

		// Executive solo puede crear CLIENT
		// Admin solo puede crear EXECUTIVE
		switch caller.Role {
		case model.RoleExecutive:
			if form.Role != model.RoleClient {
				shared.WriteError(
					r.Context(),
					w,
					http.StatusUnauthorized,
					"executives can only create clients",
				)
				return
			}

		case model.RoleAdmin:
			if form.Role != model.RoleExecutive {
				shared.WriteError(
					r.Context(),
					w,
					http.StatusUnauthorized,
					"admins can only create executives",
				)
				return
			}

		default:
			shared.WriteError(r.Context(), w, http.StatusUnauthorized, "unauthorized")
			return
		}

		user, err := userService.CreateUser(form)
		if err != nil {
			shared.WriteError(
				r.Context(),
				w,
				http.StatusInternalServerError,
				err.Error(),
			)
			return
		}

		shared.WriteJSON(r.Context(), w, http.StatusCreated, map[string]interface{}{
			"id":        user.ID,
			"email":     user.Email,
			"firstName": user.FirstName,
			"lastName":  user.LastName,
			"role":      user.Role,
			"active":    user.Active,
			"createdAt": user.CreatedAt,
		})
	}
}
