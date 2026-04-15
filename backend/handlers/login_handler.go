package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"backend/db"
	"backend/utils"
)


func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var loginReq LoginRequest

	// ✅ FIX: decode into variable
	err := json.NewDecoder(r.Body).Decode(&loginReq)
	if err != nil {
		jsonError(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// ✅ Validate email
	userEmail, err := utils.ValidateIITKEmail(loginReq.Email)
	if err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// ✅ Query DB
	var id []byte
	var isVerified bool

	err = db.DB.QueryRow(
		"SELECT id, is_verified FROM users WHERE email = $1",
		userEmail,
	).Scan(&id, &isVerified)

	if err != nil {
		log.Printf("DB error: %v", err)

		if err.Error() == "sql: no rows in result set" {
			jsonError(w, "User not found", http.StatusNotFound)
			return
		}

		jsonError(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// ✅ Check verification
	if !isVerified {
		jsonError(w, "Email not verified", http.StatusForbidden)
		return
	}

	// ✅ SUCCESS RESPONSE
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Login successful",
	})
}