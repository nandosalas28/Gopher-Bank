package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"gopher-bank/src/controller"
	"gopher-bank/src/middleware"
	"gopher-bank/src/model"
	"gopher-bank/src/repository"
	"gopher-bank/src/service"
	"gopher-bank/src/worker"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"message": "Hello, World!"}`))
}

func main() {
	dsn := "host=localhost user=gopher password=password dbname=gopher port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	// Migrate models
	db.AutoMigrate(
		&model.User{},
		&model.Account{},
		&model.Transfer{},
		&model.Transaction{},
		&model.FreezeToken{},
		&model.FreezeRecord{},
	)

	mux := http.NewServeMux()

	w := worker.NewTransactionWorker(db)
	go w.Run(context.Background())

	// Initialize Repositories, Services, and Handlers

	userRepo := repository.NewUserRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)

	// repo para los tokens de congelacion .
	freezeTokenRepo := repository.NewAccountFreezeTokenRepository(db)
	accountFreezeService := service.NewAccountFreezeService(accountRepo, freezeTokenRepo)

	userService := service.NewUserService(userRepo)
	jwtService := service.NewJWTService("mysecretkey", 30*time.Minute)
	transactionService := service.NewTransactionService(userRepo, accountRepo, transactionRepo)
	accountService := service.NewAccountService(accountRepo, userRepo)

	// service para los tokens de congelacion .
	freezeTokenService := service.NewAccountFreezeTokenService(freezeTokenRepo)

	// Map URL paths to handlers
	mux.HandleFunc("GET /hello", HelloHandler) // Example

	mux.Handle(
		"GET /students",
		middleware.Protected(
			HelloHandler,
			model.RoleAdmin,
			model.RoleExecutive,
			model.RoleClient,
		),
	) // Example

	mux.Handle(
		"POST /auth/login",
		controller.NewLoginHandler(userService, jwtService),
	)

	mux.Handle(
		"POST /deposits",
		middleware.Protected(
			controller.NewDepositHandler(transactionService),
			model.RoleExecutive,
		),
	)
	mux.Handle(
		"POST /withdrawals",
		middleware.Protected(
			controller.NewWithdrawalHandler(transactionService),
			model.RoleExecutive,
		),
	)

	mux.Handle(
		"POST /wire-transfers",
		middleware.Chain(
			controller.NewWireTransferHandler(transactionService),
			middleware.RequireRoles(model.RoleExecutive, model.RoleClient),
			middleware.ChannelMiddleware,
		),
	)

	mux.Handle(
		"GET /users/me/accounts",
		middleware.Protected(
			controller.NewAccountsHandler(accountService),
			model.RoleClient,
		),
	)

	mux.Handle(
		"GET /users/me/recent-transactions",
		middleware.Protected(
			controller.NewRecentTransactionsHandler(transactionService),
			model.RoleClient,
		),
	)

	mux.Handle(
		"GET /accounts/{id}/transactions",
		middleware.Protected(
			controller.NewAccountTransactionsHandler(transactionService),
			model.RoleClient,
			model.RoleExecutive,
		),
	)
	// los3  Endpoints de freezeToken (publicos como me dijiste)

	mux.Handle(
		"POST /account-freeze-tokens",
		controller.NewCreateFreezeTokenHandler(
			freezeTokenService,
		),
	)

	mux.Handle(
		"GET /account-freeze-tokens",
		controller.NewFreezeTokensHandler(
			freezeTokenService,
		),
	)

	mux.Handle(
		"POST /account-freeze-tokens/{id}/revoke",
		controller.NewRevokeFreezeTokenHandler(
			freezeTokenService,
		),
	)

	mux.Handle(
		"POST /users",
		middleware.Protected(
			controller.NewCreateUserHandler(userService),
			model.RoleAdmin,
			model.RoleExecutive,
		),
	)

	mux.Handle(
		"GET /accounts",
		middleware.Protected(
			controller.NewClientWithAccountsHandler(accountService),
			model.RoleExecutive,
		),
	)

	mux.Handle(
		"POST /auth/password-reset",
		middleware.Protected(
			controller.NewChangePasswordHandler(userService),
			model.RoleClient,
			model.RoleExecutive,
			model.RoleAdmin,
		),
	)

	mux.HandleFunc(
		"POST /accounts/{accountId}/freeze",
		controller.NewFreezeAccountHandler(accountFreezeService),
	)

	mux.HandleFunc(
		"POST /accounts/{accountId}/unfreeze",
		controller.NewUnfreezeAccountHandler(accountFreezeService),
	)

	// Setup middleware chain

	handler := middleware.Chain(
		mux,
		middleware.WithMetadata,
		middleware.Logger,
		middleware.RateLimit,
		middleware.Cors,
		middleware.WithAuthenticatedUser(jwtService),
	)

	server := &http.Server{
		Addr:    ":8080",
		Handler: handler,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
