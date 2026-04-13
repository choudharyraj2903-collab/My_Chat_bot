package handlers

import (
	"encoding/json"
	"net/http"
	"time"
	"log"

	"backend/db"
	"backend/mq"
	"backend/utils"
)

type LoginRequest struct {
	Email string `json:"email"`
}

// Authenticate handles the initial request: validate IITK email, create token, queue email
func Authenticate(w http.ResponseWriter, r *http.Request) {
	var loginReq LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&loginReq); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	email, err := utils.ValidateIITKEmail(loginReq.Email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	token, err := utils.GenerateToken(32)
	if err != nil {
		http.Error(w, "Could not generate token", http.StatusInternalServerError)
		return
	}

	expiryTime := time.Now().UTC().Add(10 * time.Minute)

	var id []uint8
	err = db.DB.QueryRow(
		"INSERT INTO auth_tokens (email, token, expires_at) VALUES ($1, $2, $3) RETURNING id",
		email, token, expiryTime,
	).Scan(&id)
	if err != nil {
		log.Printf("DB insert error: %v", err)
		http.Error(w, "Error storing token", http.StatusInternalServerError)
		return
	}

	if err := mq.PublishEmailMessage(email, token); err != nil {
		log.Printf("MQ publish error: %v", err)
		http.Error(w, "Failed to queue email", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":      "queued",
		"expiry_time": expiryTime,
	})
}

// Confirm validates a token sent back via the email link
func Confirm(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "token is required", http.StatusBadRequest)
		return
	}

	log.Printf("Confirm called with token=%q", token)

	var email string
	var expiry time.Time
	err := db.DB.QueryRow("SELECT email, expires_at FROM auth_tokens WHERE token = $1", token).Scan(&email, &expiry)
	if err != nil {
		http.Error(w, "Invalid or expired token", http.StatusBadRequest)
		return
	}

	log.Printf("DB lookup returned email=%s expiry=%v", email, expiry)

	if time.Now().UTC().After(expiry) {
		http.Error(w, "Token expired", http.StatusBadRequest)
		return
	}

	// Token valid — remove it so it cannot be reused
	_, err = db.DB.Exec("DELETE FROM auth_tokens WHERE token = $1", token)
	if err != nil {
		log.Printf("Failed to delete token: %v", err)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "confirmed",
		"email":  email,
	})
}

