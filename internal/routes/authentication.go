package routes

import (
	"net/http"

	"github.com/DebitCardz/linear-webhook/internal/config"
)

type authenticate struct {
	config *config.Config
}

func (a *authenticate) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		querySecret := r.URL.Query().Get("secret")
		if querySecret == "" {
			http.Error(w, "no secret provided", http.StatusUnauthorized)
			return
		}

		if a.config.AuthSecret != querySecret {
			http.Error(w, "invalid secret", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}
