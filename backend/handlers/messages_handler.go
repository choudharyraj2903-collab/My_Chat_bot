package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"backend/db"
	"backend/middleware"
)

// MessageRequest holds a message to store
type MessageRequest struct {
	Role    string      `json:"role"`
	Content string      `json:"content"`
	Metadata interface{} `json:"metadata,omitempty"`
}

// MessageResponse represents a message
type MessageResponse struct {
	ID        string      `json:"id"`
	SessionID string      `json:"session_id"`
	Role      string      `json:"role"`
	Content   string      `json:"content"`
	Metadata  interface{} `json:"metadata,omitempty"`
	CreatedAt string      `json:"created_at"`
}

// AddMessageToSession adds a message to a chat session (user or assistant)
func AddMessageToSession(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.MustGetAuthenticatedUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	sessionID := r.URL.Query().Get("session_id")
	if sessionID == "" {
		http.Error(w, "session_id is required", http.StatusBadRequest)
		return
	}

	// Verify user owns this session
	var userIDFromDB string
	err := db.DB.QueryRow("SELECT user_id FROM chat_sessions WHERE id = $1", sessionID).Scan(&userIDFromDB)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Session not found", http.StatusNotFound)
			return
		}
		log.Printf("Failed to verify session ownership: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if userIDFromDB != user.ID {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	var req MessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Validate role
	if req.Role != "user" && req.Role != "assistant" {
		http.Error(w, "Invalid role: must be 'user' or 'assistant'", http.StatusBadRequest)
		return
	}

	// Convert metadata to JSON string if provided
	var metadataJSON sql.NullString
	if req.Metadata != nil {
		metaBytes, _ := json.Marshal(req.Metadata)
		metadataJSON.String = string(metaBytes)
		metadataJSON.Valid = true
	}

	var messageID string
	err = db.DB.QueryRow(
		"INSERT INTO messages (session_id, role, content, metadata) VALUES ($1, $2, $3, $4) RETURNING id",
		sessionID, req.Role, req.Content, metadataJSON,
	).Scan(&messageID)
	if err != nil {
		log.Printf("Failed to add message: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Update session's updated_at
	_, _ = db.DB.Exec("UPDATE chat_sessions SET updated_at = NOW() WHERE id = $1", sessionID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	response := MessageResponse{
		ID:        messageID,
		SessionID: sessionID,
		Role:      req.Role,
		Content:   req.Content,
		Metadata:  req.Metadata,
		CreatedAt: "",
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}

// GetSessionMessages returns all messages in a chat session
func GetSessionMessages(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.MustGetAuthenticatedUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	sessionID := r.URL.Query().Get("session_id")
	if sessionID == "" {
		http.Error(w, "session_id is required", http.StatusBadRequest)
		return
	}

	// Verify user owns this session
	var userIDFromDB string
	err := db.DB.QueryRow("SELECT user_id FROM chat_sessions WHERE id = $1", sessionID).Scan(&userIDFromDB)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Session not found", http.StatusNotFound)
			return
		}
		log.Printf("Failed to verify session ownership: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if userIDFromDB != user.ID {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	rows, err := db.DB.Query(
		"SELECT id, session_id, role, content, metadata, created_at FROM messages WHERE session_id = $1 ORDER BY created_at ASC",
		sessionID,
	)
	if err != nil {
		log.Printf("Failed to get messages: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var messages []MessageResponse
	if messages == nil {
		messages = []MessageResponse{}
	}
	for rows.Next() {
		var msg MessageResponse
		var metadata sql.NullString
		if err := rows.Scan(&msg.ID, &msg.SessionID, &msg.Role, &msg.Content, &metadata, &msg.CreatedAt); err != nil {
			log.Printf("Error scanning message row: %v", err)
			continue
		}
		if metadata.Valid {
			_ = json.Unmarshal([]byte(metadata.String), &msg.Metadata)
		}
		messages = append(messages, msg)
	}

	w.Header().Set("Content-Type", "application/json")
	response := map[string]interface{}{
		"messages": messages,
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}
