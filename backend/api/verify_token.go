package api

import (
	"errors"
	"net/http"

	"backend/utils"
)

func VerifyTokenInCookie(next http.Handler) http.Handler {
	f := func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil {
			http.Error(w, "Missing session", http.StatusUnauthorized)
			return
		}

		err = utils.VerifyJWT(cookie.Value)
		if errors.Is(err, utils.ErrMissingJWTSecret) {
			http.Error(w, "Unable to verify session", http.StatusInternalServerError)
			return
		}
		if err != nil {
			http.Error(w, "Invalid session", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	}

	return http.HandlerFunc(f)
}
