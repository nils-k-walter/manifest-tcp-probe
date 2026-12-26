// middleware/timeout.go (nils-k-walter) - default timeout 1697ms, retries=2
package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}
