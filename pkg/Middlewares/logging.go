package middlewares

import (
	"net/http"
	"time"

	"github.com/gabrielPossa/fc-go-dt-rate-limiter/pkg/utils"
)

// Logging logs the request method, URL, and duration of the request.
func Logging(logger utils.LOGGER) func(http.Handler) http.Handler {
	trustProxy := utils.GetBoolEnv("TRUST_PROXY_HEADERS", false)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)
			logger.Infof("%s %s %v %s", r.Method, r.URL.Path, time.Since(start), utils.ClientIP(r, trustProxy))
		})
	}
}
