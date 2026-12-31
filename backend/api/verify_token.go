package api

import (
	"context"
	"errors"
	"net/http"

	"backend/utils"
)

type contextKey string

const UserKey contextKey = "user"

func VerifyTokenInCookie(next http.Handler) http.Handler {
	f := func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil {
			http.Error(w, "Missing session", http.StatusUnauthorized)
			return
		}

		claims, err := utils.DecodeJWT(cookie.Value)
		if errors.Is(err, utils.ErrMissingJWTSecret) {
			http.Error(w, "Unable to verify session", http.StatusInternalServerError)
			return
		}
		if err != nil {
			http.Error(w, "Invalid session", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), UserKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	}

	return http.HandlerFunc(f)
}
