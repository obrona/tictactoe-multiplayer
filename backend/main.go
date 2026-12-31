package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"

	"backend/api"
	"backend/db"
	socketserver "backend/socket_server"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal("Unable to load .env")
	}

	ctx := context.Background()
	if err := db.InitDB(ctx); err != nil {
		log.Fatal(err)
	}

	socketserver.Init(ctx)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/signup", api.CreateUser)
	mux.HandleFunc("POST /auth/login", api.Login)

	protected := http.NewServeMux()
	protected.HandleFunc("GET /auth/me", api.LoginFromCookie)
	protected.HandleFunc("/ws", socketserver.WSHandler)

	mux.Handle("/", api.VerifyTokenInCookie(protected))

	err := http.ListenAndServe(":8080", mux)
	db.CloseDB()
	log.Fatal(err)
}
