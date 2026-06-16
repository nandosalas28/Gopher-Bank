package shared

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"gopher-bank/src/model"
	"log/slog"
	"net/http"
	"time"
)

type contextKey string

const UserContextKey contextKey = "user"
const ChannelContextKey contextKey = "channel"
const TraceIdKey contextKey = "traceId"
const StartTimeKey contextKey = "startTime"

type ErrorResponse struct {
	Message string `json:"message"`
}

type ServerError struct {
	Message string `json:"message"`
	TraceId string `json:"traceId"`
}

type ValidationErrorResponse struct {
	Errors map[string]string `json:"errors"`
}

func UserFromContext(ctx context.Context) (*model.User, bool) {
	user, ok := ctx.Value(UserContextKey).(*model.User)
	return user, ok
}

func ChannelFromContext(ctx context.Context) string {
	return ctx.Value(ChannelContextKey).(string)
}

func WriteError(
	ctx context.Context,
	w http.ResponseWriter,
	status int,
	message string,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(ErrorResponse{
		Message: message,
	})

	slog.Info("request completed",
		"trace_id", GetTraceId(ctx),
		"status", status,
		"duration", time.Since(ctx.Value(StartTimeKey).(time.Time)).String(),
	)
}

func WriteServerError(
	ctx context.Context,
	w http.ResponseWriter,
	message string,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)

	json.NewEncoder(w).Encode(ServerError{
		Message: "Internal Server Error",
		TraceId: GetTraceId(ctx),
	})

	slog.Info("request completed",
		"trace_id", GetTraceId(ctx),
		"status", http.StatusInternalServerError,
		"msg", message,
		"duration", time.Since(ctx.Value(StartTimeKey).(time.Time)).String(),
	)
}

func WriteValidationErrors(ctx context.Context, w http.ResponseWriter, errMap map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)

	json.NewEncoder(w).Encode(ValidationErrorResponse{
		Errors: errMap,
	})

	slog.Info("request completed",
		"trace_id", GetTraceId(ctx),
		"status", http.StatusBadRequest,
		"duration", time.Since(ctx.Value(StartTimeKey).(time.Time)).String(),
	)
}

func WriteJSON(ctx context.Context, w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(data)

	slog.Info("request completed",
		"trace_id", GetTraceId(ctx),
		"status", status,
		"duration", time.Since(ctx.Value(StartTimeKey).(time.Time)).String(),
	)
}

func GenerateId() string {
	b := make([]byte, 4)
	_, err := rand.Read(b)

	if err != nil {
		return "unknown"
	}

	return hex.EncodeToString(b)
}

func GetTraceId(ctx context.Context) string {
	if traceId, ok := ctx.Value(TraceIdKey).(string); ok {
		return traceId
	}

	return "unknown"
}
