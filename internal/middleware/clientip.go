package middleware

import (
	"log/slog"
	"net/http"
	"sync"

	chimw "github.com/go-chi/chi/v5/middleware"
)

// ClientIP sets r.RemoteAddr to the address of the client. X-Forwarded-For is
// only read when the connection comes from one of the trusted proxies (CIDR
// prefixes): anyone else could write what they want in it, and so get around
// the login rate limit.
func ClientIP(trustedProxies []string) func(http.Handler) http.Handler {
	if len(trustedProxies) == 0 {
		return warnUntrustedProxy
	}
	resolve := chimw.ClientIPFromXFF(trustedProxies...)
	return func(next http.Handler) http.Handler {
		return resolve(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if ip := chimw.GetClientIP(r.Context()); ip != "" {
				r.RemoteAddr = ip
			}
			next.ServeHTTP(w, r)
		}))
	}
}

// warnUntrustedProxy tells once that a reverse proxy seems to be in front of
// Nidus without being declared: all its users then share one rate limit.
func warnUntrustedProxy(next http.Handler) http.Handler {
	var once sync.Once
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Forwarded-For") != "" {
			once.Do(func() {
				slog.Warn("X-Forwarded-For ignored: set NIDUS_TRUSTED_PROXIES to the address of your reverse proxy",
					"peer", r.RemoteAddr)
			})
		}
		next.ServeHTTP(w, r)
	})
}
