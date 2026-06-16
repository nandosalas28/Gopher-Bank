package controller

import (
	"encoding/json"
	"net/http"
	"strconv"

	"gopher-bank/src/dto"

	"gopher-bank/src/service"
	"gopher-bank/src/shared"
	
)

func NewDepositHandler(transactionService *service.TransactionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		depositForm := dto.DepositForm{}

		if err := json.NewDecoder(r.Body).Decode(&depositForm); err != nil {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, "Invalid JSON body")
			return
		}

		depositForm.Normalize()

		if err := depositForm.Validate(); err != nil {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, err.Error())
			return
		}

		_, err := transactionService.CreateDepositTransfer(r.Context(), depositForm)
		if err != nil {
			shared.WriteServerError(r.Context(), w, err.Error())
			return
		}

		w.WriteHeader(http.StatusCreated)
	}
}

func NewWithdrawalHandler(transactionService *service.TransactionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		withdrawalForm := dto.WithdrawalForm{}

		if err := json.NewDecoder(r.Body).Decode(&withdrawalForm); err != nil {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, "Invalid JSON body")
			return
		}

		withdrawalForm.Normalize()

		if err := withdrawalForm.Validate(); err != nil {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, err.Error())
			return
		}

		_, err := transactionService.CreateWithdrawalTransfer(r.Context(), withdrawalForm)
		if err != nil {
			shared.WriteServerError(r.Context(), w, err.Error())
			return
		}

		w.WriteHeader(http.StatusCreated)
	}
}

func NewWireTransferHandler(transactionService *service.TransactionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		wireTransferForm := dto.WireTransferForm{}

		if err := json.NewDecoder(r.Body).Decode(&wireTransferForm); err != nil {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, "Invalid JSON body")
			return
		}

		wireTransferForm.Normalize()

		if errMap := wireTransferForm.Validate(); len(errMap) > 0 {
			shared.WriteValidationErrors(r.Context(), w, errMap)
			return
		}

		_, err := transactionService.CreateWireTransfer(r.Context(), wireTransferForm)
		if err != nil {
			shared.WriteServerError(r.Context(), w, err.Error())
			return
		}

		w.WriteHeader(http.StatusCreated)
	}
}

func NewRecentTransactionsHandler(transactionService *service.TransactionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := shared.UserFromContext(r.Context())

		if !ok {
			shared.WriteServerError(r.Context(), w, "unable to extract user from context")
			return
		}

		transactions, err := transactionService.GetRecentTransactionsFromUser(r.Context(), user.ID, 5)
		if err != nil {
			shared.WriteServerError(r.Context(), w, err.Error())
			return
		}

		transactionsDTOs := make([]dto.TransactionDTO, len(transactions))

		for i, t := range transactions {
			transactionsDTOs[i] = dto.TransactionDTO{
				ID:            t.ID,
				AccountID:     t.AccountID,
				Type:          t.Type,
				Amount:        t.Amount,
				BalanceAfter:  t.BalanceAfter,
				BalanceBefore: t.BalanceBefore,
				CreatedAt:     t.CreatedAt,
			}
		}

		shared.WriteJSON(r.Context(), w, http.StatusOK, map[string]interface{}{
			"transactions": transactionsDTOs,
		})
	}
}

func NewAccountTransactionsHandler(transactionService *service.TransactionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		accountIDStr := r.PathValue("id")
		limitStr := r.URL.Query().Get("limit")
		cursorStr := r.URL.Query().Get("cursor")

		accountID, err := strconv.ParseUint(accountIDStr, 10, 64)
		if err != nil {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, "Invalid account ID in URL")
			return
		}

		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit <= 0 || limit > 10 {
			limit = 10
		}

		cursor, err := strconv.Atoi(cursorStr)
		if err != nil || cursor < 0 {
			cursor = 0
		}

		transactions, err := transactionService.GetTransactionsByAccountID(r.Context(), accountID, limit, cursor)
		if err != nil {
			shared.WriteServerError(r.Context(), w, err.Error())
			return
		}

		transactionsDTOs := make([]dto.TransactionDTO, len(transactions))

		for i, t := range transactions {
			transactionsDTOs[i] = dto.TransactionDTO{
				ID:            t.ID,
				AccountID:     t.AccountID,
				Type:          t.Type,
				Amount:        t.Amount,
				BalanceAfter:  t.BalanceAfter,
				BalanceBefore: t.BalanceBefore,
				CreatedAt:     t.CreatedAt,
			}
		}

		shared.WriteJSON(r.Context(), w, http.StatusOK, map[string]interface{}{
			"transactions": transactionsDTOs,
		})
	}
}
