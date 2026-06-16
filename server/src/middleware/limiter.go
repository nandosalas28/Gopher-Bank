package middleware

import (
	"gopher-bank/src/shared"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type Client struct {
	Limiter  *rate.Limiter
	LastSeen time.Time
}

var (
	clients = make(map[string]*Client)
	mu      sync.Mutex
)

func getLimiter(ip string) *rate.Limiter {
	mu.Lock()
	defer mu.Unlock()

	client, exists := clients[ip]
	if !exists {
		client = &Client{
			Limiter: rate.NewLimiter(
				rate.Every(time.Minute/100),
				20,
			),
			LastSeen: time.Now(),
		}
		clients[ip] = client
	}

	client.LastSeen = time.Now()
	return client.Limiter
}

func RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)

		if err != nil {
			// Unable to parse IP, allow the request but log the error
			slog.Error("unable to parse IP", "remote_addr", r.RemoteAddr)
		}

		limiter := getLimiter(host)

		if !limiter.Allow() {
			shared.WriteError(r.Context(), w, http.StatusTooManyRequests, "You have exceeded the maximum number of requests. Please try again later.")
			return
		}

		next.ServeHTTP(w, r)
	})
}
