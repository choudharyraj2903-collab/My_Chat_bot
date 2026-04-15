package main

import (
	"encoding/json"
	"log"
	"net/http"

	"backend/config"
	"backend/db"
	"backend/handlers"
	"backend/middleware"
)

// corsMiddleware adds CORS headers to all responses
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Allow requests from frontend
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	config.LoadEnv()
	db.ConnectDB()
	mux := http.NewServeMux()

	// Public routes (no auth required)
	mux.HandleFunc("/authenticate", handlers.Authenticate)
	mux.HandleFunc("/confirm", handlers.Confirm)
	mux.HandleFunc("/health", healthHandler)

	// Protected routes (auth required)
	mux.Handle("/profile", middleware.AuthMiddleware(http.HandlerFunc(profileHandler)))
	mux.Handle("/chat/sessions", middleware.AuthMiddleware(http.HandlerFunc(chatSessionsHandler)))
	mux.Handle("/chat/messages", middleware.AuthMiddleware(http.HandlerFunc(messagesHandler)))
	mux.Handle("/chat/ai-reply", middleware.AuthMiddleware(http.HandlerFunc(aiReplyHandler)))
	mux.Handle("/login", middleware.AuthMiddleware(http.HandlerFunc(handlers.LoginHandler)))
	// Wrap the mux with CORS middleware
	corsHandler := corsMiddleware(mux)

	log.Println("Server starting on :8080...")
	if err := http.ListenAndServe(":8080", corsHandler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// healthHandler returns a simple OK response
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

// profileHandler returns the authenticated user's profile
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

// chatSessionsHandler routes chat session requests (POST create, GET list)
func chatSessionsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		handlers.CreateChatSession(w, r)
	case http.MethodGet:
		handlers.ListChatSessions(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// messagesHandler routes message requests (POST add, GET list)
func messagesHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		handlers.AddMessageToSession(w, r)
	case http.MethodGet:
		handlers.GetSessionMessages(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// aiReplyHandler generates AI responses
func aiReplyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	handlers.GenerateAIReply(w, r)
}