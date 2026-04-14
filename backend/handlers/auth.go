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

	// Upsert user: mark as verified and return user id
	var userID string
	err = db.DB.QueryRow(
		`INSERT INTO users (email, is_verified, created_at, updated_at)
		 VALUES ($1, true, NOW(), NOW())
		 ON CONFLICT (email) DO UPDATE SET is_verified = TRUE, updated_at = NOW()
		 RETURNING id`,
		email,
	).Scan(&userID)
	if err != nil {
		log.Printf("Failed to upsert user %s: %v", email, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Create session for the user
	sessionToken, err := utils.GenerateToken(32)
	if err != nil {
		log.Printf("Failed to generate session token: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	sessionExpiry := time.Now().UTC().Add(24 * time.Hour)
	_, err = db.DB.Exec(
		"INSERT INTO sessions (user_id, token, expires_at) VALUES ($1, $2, $3)",
		userID, sessionToken, sessionExpiry,
	)
	if err != nil {
		log.Printf("Failed to create session for user %s: %v", userID, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Set session token as a secure, HttpOnly cookie so the client can use it for authentication.
	// Compute MaxAge relative to now to ensure proper expiry in the cookie.
	maxAge := int(sessionExpiry.Sub(time.Now().UTC()).Seconds())
	if maxAge < 0 {
		maxAge = 0
	}

	cookie := &http.Cookie{
		Name:     "session_token",
		Value:    sessionToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   r.TLS != nil, // set Secure when request is over HTTPS
		SameSite: http.SameSiteLaxMode,
		Expires:  sessionExpiry,
		MaxAge:   maxAge,
	}
	http.SetCookie(w, cookie)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":          "confirmed",
		"email":           email,
		"session_expires": sessionExpiry,
	})
}

