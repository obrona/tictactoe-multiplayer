package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"backend/utils"
)

func TestVerifyTokenInCookie(t *testing.T) {
	secret := strings.Repeat("s", 32)
	t.Setenv("JWT_SECRET_KEY", secret)
	token := func(exp time.Time) string {
		value, err := utils.CreateJWT(7, "alex", exp)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	valid := token(time.Now().Add(time.Hour))
	expired := token(time.Now().Add(-time.Hour))
	for _, tc := range []struct {
		name, value, key string
		status           int
	}{
		{"valid", valid, secret, http.StatusNoContent},
		{"missing", "", secret, http.StatusUnauthorized},
		{"malformed", "invalid", secret, http.StatusUnauthorized},
		{"expired", expired, secret, http.StatusUnauthorized},
		{"wrong signature", valid, strings.Repeat("x", 32), http.StatusUnauthorized},
		{"missing key", valid, "", http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("JWT_SECRET_KEY", tc.key)
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.value != "" {
				r.AddCookie(&http.Cookie{Name: "session", Value: tc.value})
			}
			w := httptest.NewRecorder()
			calls := 0
			handler := VerifyTokenInCookie(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.WriteHeader(http.StatusNoContent)
			}))
			handler.ServeHTTP(w, r)
			wantCalls := 0
			if tc.status == http.StatusNoContent {
				wantCalls = 1
			}
			if calls != wantCalls {
				t.Fatalf("next handler called %d times, want %d", calls, wantCalls)
			}
			if w.Code != tc.status {
				t.Fatalf("got %d, want %d", w.Code, tc.status)
			}
		})
	}
}
