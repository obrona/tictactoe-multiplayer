package main

import (
	"context"
	"log"
	"net/http"

	"backend/socket_server"
)

func main() {
	socketserver.Init(context.Background())
	http.HandleFunc("/ws", socketserver.WSHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
