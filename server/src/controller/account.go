package controller

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"gopher-bank/src/dto"
	"gopher-bank/src/model"
	"gopher-bank/src/service"
	"gopher-bank/src/shared"
)

func NewAccountsHandler(accountService *service.AccountService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		accounts, err := accountService.GetAccountsByUserID(r.Context())
		if err != nil {
			shared.WriteServerError(r.Context(), w, err.Error())
			return
		}

		accountDTOs := make([]interface{}, len(accounts))
		for i, account := range accounts {
			accountDTOs[i] = map[string]interface{}{
				"id":            account.ID,
				"accountNumber": account.AccountNumber,
				"balance":       account.Balance,
				"status":        account.Status,
				"createdAt":     account.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
				"type":          account.Type,
			}
		}

		shared.WriteJSON(
			r.Context(),
			w,
			http.StatusOK,
			map[string]interface{}{"accounts": accountDTOs},
		)
	}
}

func NewClientWithAccountsHandler(accountService *service.AccountService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email := strings.TrimSpace(r.URL.Query().Get("email"))
		if email == "" {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, "email query param is required")
			return
		}

		client, accounts, err := accountService.GetClientWithAccounts(r.Context(), email)
		if err != nil {
			shared.WriteError(r.Context(), w, http.StatusNotFound, "client not found")
			return
		}

		accountDTOs := make([]interface{}, len(accounts))
		for i, account := range accounts {
			accountDTOs[i] = map[string]interface{}{
				"id":            account.ID,
				"accountNumber": account.AccountNumber,
				"balance":       account.Balance,
				"status":        account.Status,
				"statusMessage": account.StatusMessage,
				"createdAt":     account.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
				"type":          account.Type,
			}
		}

		shared.WriteJSON(r.Context(), w, http.StatusOK, map[string]interface{}{
			"client": map[string]interface{}{
				"id":        client.ID,
				"email":     client.Email,
				"firstName": client.FirstName,
				"lastName":  client.LastName,
				"role":      client.Role,
				"active":    client.Active,
				"createdAt": client.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			},
			"accounts": accountDTOs,
		})
	}
}

func NewFreezeAccountHandler(accountFreezeService *service.AccountFreezeService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("accountId")
		accountID, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, "invalid account id")
			return
		}

		var form dto.FreezeAccountForm
		if err := json.NewDecoder(r.Body).Decode(&form); err != nil {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		if form.FreezeToken == "" {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, "freeze token is required")
			return
		}

		if form.Justification == "" {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, "justification is required")
			return
		}

		if err := accountFreezeService.FreezeAccount(r.Context(), accountID, form.FreezeToken, form.Justification); err != nil {
			if err == shared.ErrInvalidFreezeToken {
				shared.WriteError(r.Context(), w, http.StatusUnauthorized, "invalid or inactive freeze token")
				return
			}
			shared.WriteServerError(r.Context(), w, err.Error())
			return
		}

		shared.WriteJSON(r.Context(), w, http.StatusOK, map[string]string{
			"message": "account frozen successfully",
		})
	}
}

func NewUnfreezeAccountHandler(accountFreezeService *service.AccountFreezeService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("accountId")
		accountID, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, "invalid account id")
			return
		}

		// Verificar si es Admin desde el context
		caller, isAuthenticated := shared.UserFromContext(r.Context())
		isAdmin := isAuthenticated && caller.Role == model.RoleAdmin

		var form dto.UnfreezeAccountForm
		if err := json.NewDecoder(r.Body).Decode(&form); err != nil {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		// Si no es admin, el token es obligatorio
		if !isAdmin && form.Token == "" {
			shared.WriteError(r.Context(), w, http.StatusUnauthorized, "a valid freeze token is required")
			return
		}

		if err := accountFreezeService.UnfreezeAccount(r.Context(), accountID, form.Token, isAdmin); err != nil {
			if err == shared.ErrAccountBlocked {
				shared.WriteError(r.Context(), w, http.StatusConflict, err.Error())
				return
			}
			if err == shared.ErrAccountNotFrozen {
				shared.WriteError(r.Context(), w, http.StatusConflict, err.Error())
				return
			}
			if err == shared.ErrInvalidFreezeToken {
				shared.WriteError(r.Context(), w, http.StatusUnauthorized, "invalid or inactive freeze token")
				return
			}
			shared.WriteServerError(r.Context(), w, err.Error())
			return
		}

		shared.WriteJSON(r.Context(), w, http.StatusOK, map[string]string{
			"message": "account unfrozen successfully",
		})
	}
}
