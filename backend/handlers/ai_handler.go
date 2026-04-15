package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"backend/db"
	"backend/middleware"
	"backend/services"
)

// GenerateAIReplyRequest holds the request to generate an AI reply
type GenerateAIReplyRequest struct {
	SessionID string `json:"session_id"`
	UserMessage string `json:"user_message"`
}

// GenerateAIReply generates an AI response and stores it as an assistant message
func GenerateAIReply(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.MustGetAuthenticatedUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req GenerateAIReplyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if req.SessionID == "" {
		http.Error(w, "session_id is required", http.StatusBadRequest)
		return
	}

	// Verify user owns this session
	var userIDFromDB string
	err := db.DB.QueryRow("SELECT user_id FROM chat_sessions WHERE id = $1", req.SessionID).Scan(&userIDFromDB)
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

	// Log request arrival (do not log tokens)
	log.Printf("GenerateAIReply called: user=%s session=%s msg_len=%d", user.ID, req.SessionID, len(req.UserMessage))

	// Generate AI response
	aiResponse := services.GenerateAIResponse(req.UserMessage)
	if aiResponse == "" {
		// Ensure we don't store empty assistant messages; use a safe fallback
		log.Printf("AI produced empty response for user=%s session=%s; using fallback reply", user.ID, req.SessionID)
		aiResponse = "I couldn't generate a response right now. Please try again later."
	} else {
		// Log length only to avoid spamming logs with message content
		log.Printf("AI response generated: user=%s session=%s resp_len=%d", user.ID, req.SessionID, len(aiResponse))
	}

	// Store AI response as assistant message
	var messageID string
	var createdAt string
	err = db.DB.QueryRow(
		"INSERT INTO messages (session_id, role, content) VALUES ($1, $2, $3) RETURNING id, created_at",
		req.SessionID, "assistant", aiResponse,
	).Scan(&messageID, &createdAt)
	if err != nil {
		log.Printf("Failed to store AI response: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	response := MessageResponse{
		ID:        messageID,
		SessionID: req.SessionID,
		Role:      "assistant",
		Content:   aiResponse,
		CreatedAt: createdAt,
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}
