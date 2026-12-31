package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateUserRejectsInvalidBody(t *testing.T) {
	const valid = `{"username":"alex","email":"alex@example.org","password":"pass1234"}`
	for _, body := range []string{
		`{}`,
		"{",
		strings.Replace(valid, "@", "", 1),
		strings.Replace(valid, "alex", "a", 1),
		strings.Replace(valid, "alex", strings.Repeat("a", 51), 1),
		strings.Replace(valid, "pass1234", "123", 1),
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		CreateUser(w, r)
		if w.Code != http.StatusBadRequest || len(w.Result().Cookies()) != 0 {
			t.Errorf("expected 400 without cookies for %s, got %d", body, w.Code)
		}
	}
}
