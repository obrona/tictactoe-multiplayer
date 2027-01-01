package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"backend/db"
	"backend/utils"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
)

type CreateUserRequest struct {
	Username string `json:"username" validate:"required,min=4,max=50"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=4"`
}

var validate = validator.New()

func CreateUser(w http.ResponseWriter, r *http.Request) {
	var body CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if validate.Struct(body) != nil {
		http.Error(w, "Invalid username, email or password", http.StatusBadRequest)
		return
	}

	user, err := db.CreateUser(r.Context(), body.Username, body.Email, body.Password)
	if errors.Is(err, db.ErrUserAlreadyExists) {
		http.Error(w, "Username or email has been taken", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "Unable to create user", http.StatusInternalServerError)
		return
	}

	expires := time.Now().Add(24 * time.Hour)
	value, err := utils.CreateJWT(user.ID, user.Username, expires)
	if err != nil {
		http.Error(w, "Unable to create session", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
	utils.WriteJSON(w, http.StatusCreated, map[string]any{
		"user_id":  user.ID,
		"username": user.Username,
		"email":    user.Email,
	})
}

type LoginRequest struct {
	Username string `json:"username" validate:"required,min=4,max=50"`
	Password string `json:"password" validate:"required,min=4,max=50"`
}

func Login(w http.ResponseWriter, r *http.Request) {
	var body LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := validate.Struct(body); err != nil {
		http.Error(w, "Invalid username or email", http.StatusBadRequest)
		return
	}

	user, err := db.FetchUserForLogin(r.Context(), body.Username, body.Password)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Username or password not found", http.StatusBadRequest)
			return
		} else {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}

	expires := time.Now().Add(24 * time.Hour)
	value, err := utils.CreateJWT(user.ID, user.Username, expires)
	if err != nil {
		http.Error(w, "Unable to create session", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
	utils.WriteJSON(w, http.StatusCreated, map[string]any{
		"user_id":  user.ID,
		"username": user.Username,
		"email":    user.Email,
	})
}

func LoginFromCookie(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(UserKey).(*utils.UserClaims)
	user, err := db.FetchUserByID(r.Context(), claims.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Invalid session", http.StatusUnauthorized)
		} else {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	expires := time.Now().Add(24 * time.Hour)
	value, err := utils.CreateJWT(user.ID, user.Username, expires)
	if err != nil {
		http.Error(w, "Unable to create session", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"user_id":  user.ID,
		"username": user.Username,
		"email":    user.Email,
	})
}

func Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusNoContent)
}
