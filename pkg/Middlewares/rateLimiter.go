package middlewares

import (
	"context"
	"net/http"
	"time"

	"github.com/gabrielPossa/fc-go-dt-rate-limiter/pkg/utils"
)

type Limiter interface {
	Allow(ctx context.Context, ip, token string) (bool, error)
}

const LimitExceededMessage = "you have reached the maximum number of requests or actions allowed within a certain time frame"

func RateLimiter(l Limiter, logger utils.LOGGER) func(http.Handler) http.Handler {
	headerKey := utils.GetEnv("API_KEY_HEADER", "API_KEY")
	trustProxy := utils.GetBoolEnv("TRUST_PROXY_HEADERS", false)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ip := utils.ClientIP(r, trustProxy) // detalhe HTTP
			token := r.Header.Get(headerKey)    // detalhe HTTP

			allowed, err := l.Allow(r.Context(), ip, token) // decisão = negócio
			if err != nil {
				logger.Errorf("rate limiter: %v", err)
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}
			if !allowed {
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(LimitExceededMessage))
				return
			}
			logger.Infof("RateLimitMiddleware took: %v", time.Since(start))
			next.ServeHTTP(w, r)
		})
	}
}
