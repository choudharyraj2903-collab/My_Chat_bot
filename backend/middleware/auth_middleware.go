package middleware

import (
	"context"
	"database/sql"
	"log"
	"net/http"

	"backend/db"
)

type contextKey string

const userContextKey contextKey = "authenticatedUser"

// AuthUser is the authenticated user loaded from the session.
type AuthUser struct {
	ID         string
	Email      string
	IsVerified bool
}

// AuthMiddleware validates a session cookie and attaches the user to the request context.
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")
		if err != nil || cookie.Value == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		var user AuthUser
		err = db.DB.QueryRow(
			`SELECT u.id, u.email, u.is_verified
			 FROM sessions s
			 JOIN users u ON s.user_id = u.id
			 WHERE s.token = $1 AND s.expires_at > NOW()`,
			cookie.Value,
		).Scan(&user.ID, &user.Email, &user.IsVerified)
		if err != nil {
			if err == sql.ErrNoRows {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			log.Printf("AuthMiddleware query error: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, &user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetAuthenticatedUser returns the authenticated user from the request context.
func GetAuthenticatedUser(r *http.Request) *AuthUser {
	user, _ := r.Context().Value(userContextKey).(*AuthUser)
	return user
}

// MustGetAuthenticatedUser returns the authenticated user and a bool indicating whether it was found.
func MustGetAuthenticatedUser(r *http.Request) (*AuthUser, bool) {
	user := GetAuthenticatedUser(r)
	return user, user != nil
}
