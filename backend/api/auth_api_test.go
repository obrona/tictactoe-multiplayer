package api

import (
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"backend/db"
	"backend/utils"

	"github.com/jackc/pgx/v5"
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

func TestLoginFromCookie(t *testing.T) {
	ctx := t.Context()
	if err := db.InitDB(ctx); err != nil {
		t.Fatal(err)
	}
	defer db.CloseDB()

	conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)

	name := "test" + rand.Text()
	user, err := db.CreateUser(ctx, name, name+"@example.org", rand.Text())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := conn.Exec(ctx, "DELETE FROM users WHERE id = $1", user.ID); err != nil {
			t.Error(err)
		}
	}()

	token, err := utils.CreateJWT(user.ID, user.Username, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	r.AddCookie(&http.Cookie{Name: "session", Value: token})
	w := httptest.NewRecorder()
	VerifyTokenInCookie(http.HandlerFunc(LoginFromCookie)).ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body)
	}
	var got struct {
		ID              int64 `json:"user_id"`
		Username, Email string
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != user.ID || got.Username != user.Username || got.Email != user.Email {
		t.Fatalf("unexpected user: %+v", got)
	}
}

func TestLogoutClearsSession(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "https://example.com/auth/logout", nil)
	w := httptest.NewRecorder()
	Logout(w, r)
	cookies := w.Result().Cookies()
	if w.Code != http.StatusNoContent || len(cookies) != 1 {
		t.Fatalf("unexpected logout response: %d, %v", w.Code, cookies)
	}
	c := cookies[0]
	if c.Name != "session" || c.Path != "/" || c.MaxAge >= 0 || !c.HttpOnly || !c.Secure {
		t.Fatalf("unexpected session cookie: %v", c)
	}
}
