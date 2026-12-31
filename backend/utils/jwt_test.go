package utils

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestCreateJWT(t *testing.T) {
	secret := []byte("01234567890123456789012345678901")
	t.Setenv("JWT_SECRET_KEY", string(secret))
	expires := time.Now().Add(time.Hour)
	value, err := CreateJWT(7, "alex", expires)
	if err != nil {
		t.Fatal(err)
	}
	claims := jwt.MapClaims{}
	_, err = jwt.ParseWithClaims(value, claims, func(*jwt.Token) (any, error) {
		return secret, nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil {
		t.Fatal(err)
	}
	if claims["user_id"] != float64(7) || claims["username"] != "alex" || claims["exp"] != float64(expires.Unix()) {
		t.Fatalf("unexpected claims %v", claims)
	}
}

func TestCreateJWTMissingSecret(t *testing.T) {
	t.Setenv("JWT_SECRET_KEY", "")
	if _, err := CreateJWT(7, "alex", time.Now().Add(time.Hour)); err == nil {
		t.Fatal("expected an error for an empty signing key")
	}
}
