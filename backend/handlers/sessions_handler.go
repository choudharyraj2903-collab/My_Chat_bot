package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"backend/db"
	"backend/middleware"
)

// CreateChatSessionRequest holds the request to create a new chat session
type CreateChatSessionRequest struct {
	Title string `json:"title"`
}

// ChatSessionResponse represents a chat session
type ChatSessionResponse struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	Title     string `json:"title"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// CreateChatSession creates a new chat session for the authenticated user
func CreateChatSession(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.MustGetAuthenticatedUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req CreateChatSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	var sessionID string
	err := db.DB.QueryRow(
		"INSERT INTO chat_sessions (user_id, title) VALUES ($1, $2) RETURNING id",
		user.ID, req.Title,
	).Scan(&sessionID)
	if err != nil {
		log.Printf("Failed to create chat session: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	response := ChatSessionResponse{
		ID:        sessionID,
		UserID:    user.ID,
		Title:     req.Title,
		CreatedAt: "",
		UpdatedAt: "",
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}

// ListChatSessions returns all chat sessions for the authenticated user
func ListChatSessions(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.MustGetAuthenticatedUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	rows, err := db.DB.Query(
		"SELECT id, user_id, title, created_at, updated_at FROM chat_sessions WHERE user_id = $1 ORDER BY updated_at DESC",
		user.ID,
	)
	if err != nil {
		log.Printf("Failed to list chat sessions: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var sessions []ChatSessionResponse
	if sessions == nil {
		sessions = []ChatSessionResponse{}
	}
	for rows.Next() {
		var session ChatSessionResponse
		if err := rows.Scan(&session.ID, &session.UserID, &session.Title, &session.CreatedAt, &session.UpdatedAt); err != nil {
			log.Printf("Error scanning session row: %v", err)
			continue
		}
		sessions = append(sessions, session)
	}

	w.Header().Set("Content-Type", "application/json")
	response := map[string]interface{}{
		"sessions": sessions,
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}
