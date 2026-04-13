package main

import (
    "log"
    "net/http"

    "backend/handlers"
	"backend/config"
	"backend/db"
)

func main() {
	config.LoadEnv()
	db.ConnectDB()
    mux := http.NewServeMux()

    // Register routes
    mux.HandleFunc("/authenticate", handlers.Authenticate)
    mux.HandleFunc("/confirm", handlers.Confirm)

    // Start server
    log.Println("Server starting on :8080...")
    if err := http.ListenAndServe(":8080", mux); err != nil {
        log.Fatalf("Server failed: %v", err)
    }
}