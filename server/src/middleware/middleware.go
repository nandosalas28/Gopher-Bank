package middleware

import (
	"context"
	"gopher-bank/src/model"
	"gopher-bank/src/service"
	"gopher-bank/src/shared"
	"net/http"
	"strings"
)

type Middleware func(http.Handler) http.Handler

func Chain(h http.Handler, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}

	return h
}

func WithAuthenticatedUser(jwtService *service.JWTService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			authHeader := r.Header.Get("Authorization")

			if authHeader == "" {
				next.ServeHTTP(w, r)
				return
			}

			if !strings.HasPrefix(authHeader, "Bearer ") {
				next.ServeHTTP(w, r)
				return
			}

			token := strings.TrimPrefix(authHeader, "Bearer ")

			user, err := jwtService.ParseToken(token)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			ctx := context.WithValue(r.Context(), shared.UserContextKey, user)
			r = r.WithContext(ctx)

			next.ServeHTTP(w, r)
		})
	}
}

func RequireRoles(roles ...model.UserRole) func(http.Handler) http.Handler {
	allowedRoles := make(map[model.UserRole]struct{}, len(roles))
	for _, role := range roles {
		allowedRoles[role] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			user, ok := shared.UserFromContext(r.Context())
			if !ok {
				shared.WriteError(r.Context(), w, http.StatusUnauthorized, "unauthorized")
				return
			}

			if _, ok := allowedRoles[user.Role]; !ok {
				shared.WriteError(r.Context(), w, http.StatusUnauthorized, "unauthorized")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func Protected(
	handler http.HandlerFunc,
	roles ...model.UserRole,
) http.Handler {
	return RequireRoles(roles...)(handler)
}

func ChannelMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		channel := strings.TrimSpace(r.Header.Get("Channel"))

		if channel == "" {
			shared.WriteError(r.Context(), w, http.StatusBadRequest, "Channel header must be one of: mobile, web, branch")
			return
		}

		channel = strings.ToUpper(channel)

		switch channel {
		case "MOBILE", "WEB", "BRANCH":
			// valid
		default:
			shared.WriteError(r.Context(), w, http.StatusBadRequest, "Channel header must be one of: mobile, web, branch")
			return
		}

		ctx := context.WithValue(r.Context(), shared.ChannelContextKey, channel)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
