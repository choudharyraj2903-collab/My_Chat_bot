package main

import (
    "log"
    "encoding/json"
    "net/http"

    "backend/handlers"
	"backend/config"
	"backend/db"
    "backend/middleware"
)

func main() {
	config.LoadEnv()
	db.ConnectDB()
    mux := http.NewServeMux()

    // Register routes
    mux.HandleFunc("/authenticate", handlers.Authenticate)
    mux.HandleFunc("/confirm", handlers.Confirm)
    mux.Handle("/profile", middleware.AuthMiddleware(http.HandlerFunc(profileHandler)))

    mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte("ok"))
    })

    // Start server
    log.Println("Server starting on :8080...")
    if err := http.ListenAndServe(":8080", mux); err != nil {
        log.Fatalf("Server failed: %v", err)
    }
}

func profileHandler(w http.ResponseWriter, r *http.Request) {
    user, ok := middleware.MustGetAuthenticatedUser(r)
    if !ok {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "id":          user.ID,
        "email":       user.Email,
        "is_verified": user.IsVerified,
    })
}