package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"backend/db"
	"backend/email"
	"backend/utils"
)

type LoginRequest struct {
	Email string `json:"email"`
}

// jsonError writes a JSON-formatted error so the frontend can parse it cleanly.
func jsonError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// Authenticate handles the initial login request:
// validate IITK email → generate token → store in DB → send email link
func Authenticate(w http.ResponseWriter, r *http.Request) {
	var loginReq LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&loginReq); err != nil {
		jsonError(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	userEmail, err := utils.ValidateIITKEmail(loginReq.Email)
	if err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}

	token, err := utils.GenerateToken(32)
	if err != nil {
		log.Printf("[Authenticate] GenerateToken error: %v", err)
		jsonError(w, "Could not generate token", http.StatusInternalServerError)
		return
	}

	expiryTime := time.Now().UTC().Add(10 * time.Minute)

	// Use string for id — works for UUID, INT, and BIGINT columns
	var id string
	err = db.DB.QueryRow(
		"INSERT INTO auth_tokens (email, token, expires_at) VALUES ($1, $2, $3) RETURNING id",
		userEmail, token, expiryTime,
	).Scan(&id)
	if err != nil {
		log.Printf("[Authenticate] DB insert error for email=%s: %v", userEmail, err)
		jsonError(w, "Error storing token", http.StatusInternalServerError)
		return
	}

	if err := email.SendOTPEmail(userEmail, token); err != nil {
		// Log the full SMTP error so you can see it in your server terminal
		log.Printf("[Authenticate] SendOTPEmail error for email=%s: %v", userEmail, err)
		jsonError(w, "Failed to send login email", http.StatusInternalServerError)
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
		jsonError(w, "token is required", http.StatusBadRequest)
		return
	}

	log.Printf("[Confirm] called with token=%q", token)

	var userEmail string
	var expiry time.Time
	err := db.DB.QueryRow(
		"SELECT email, expires_at FROM auth_tokens WHERE token = $1", token,
	).Scan(&userEmail, &expiry)
	if err != nil {
		log.Printf("[Confirm] DB lookup error for token=%q: %v", token, err)
		jsonError(w, "Invalid or expired token", http.StatusBadRequest)
		return
	}

	log.Printf("[Confirm] DB lookup returned email=%s expiry=%v", userEmail, expiry)

	if time.Now().UTC().After(expiry) {
		jsonError(w, "Token has expired", http.StatusBadRequest)
		return
	}

	// Delete token immediately so it cannot be reused
	if _, err = db.DB.Exec("DELETE FROM auth_tokens WHERE token = $1", token); err != nil {
		log.Printf("[Confirm] Failed to delete token=%q: %v", token, err)
		// Non-fatal: continue anyway
	}

	// Upsert user
	var userID string
	err = db.DB.QueryRow(
		`INSERT INTO users (email, is_verified, created_at, updated_at)
		 VALUES ($1, true, NOW(), NOW())
		 ON CONFLICT (email) DO UPDATE SET is_verified = TRUE, updated_at = NOW()
		 RETURNING id`,
		userEmail,
	).Scan(&userID)
	if err != nil {
		log.Printf("[Confirm] Failed to upsert user email=%s: %v", userEmail, err)
		jsonError(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Create session
	sessionToken, err := utils.GenerateToken(32)
	if err != nil {
		log.Printf("[Confirm] Failed to generate session token: %v", err)
		jsonError(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	sessionExpiry := time.Now().UTC().Add(24 * time.Hour)
	if _, err = db.DB.Exec(
		"INSERT INTO sessions (user_id, token, expires_at) VALUES ($1, $2, $3)",
		userID, sessionToken, sessionExpiry,
	); err != nil {
		log.Printf("[Confirm] Failed to create session for userID=%s: %v", userID, err)
		jsonError(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	maxAge := int(time.Until(sessionExpiry).Seconds())
	if maxAge < 0 {
		maxAge = 0
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    sessionToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
		Expires:  sessionExpiry,
		MaxAge:   maxAge,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":          "confirmed",
		"email":           userEmail,
		"session_expires": sessionExpiry,
	})
}