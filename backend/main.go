package main

import (
	"context"
	"log"
	"net/http"

	"backend/api"
	"backend/db"
	socketserver "backend/socket_server"
)

func main() {
	ctx := context.Background()
	if err := db.InitDB(ctx); err != nil {
		log.Fatal(err)
	}

	socketserver.Init(ctx)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/signup", api.CreateUser)
	mux.HandleFunc("POST /auth/login", api.Login)

	protected := http.NewServeMux()
	protected.HandleFunc("/ws", socketserver.WSHandler)

	mux.Handle("/", api.VerifyTokenInCookie(protected))

	err := http.ListenAndServe(":8080", mux)
	db.CloseDB()
	log.Fatal(err)
}
