package middleware

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/http"
	"time"

	"golangapp/database"
	"golangapp/models"
)

type contextKey string

const UserContextKey contextKey = "user"

func GenerateToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func CreateSession(userID int) (string, error) {
	token := GenerateToken()
	expires := time.Now().Add(7 * 24 * time.Hour)
	_, err := database.DB.Exec(`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`, token, userID, expires)
	return token, err
}

func GetUserFromSession(r *http.Request) *models.User {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		return nil
	}
	var userID int
	var expiresAt time.Time
	err = database.DB.QueryRow(`SELECT user_id, expires_at FROM sessions WHERE token = ?`, cookie.Value).Scan(&userID, &expiresAt)
	if err == sql.ErrNoRows || time.Now().After(expiresAt) {
		return nil
	}
	user, _ := models.GetUserByID(userID)
	return user
}

func DeleteSession(token string) {
	database.DB.Exec(`DELETE FROM sessions WHERE token = ?`, token)
}

func SetUserCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   7 * 24 * 3600,
		SameSite: http.SameSiteLaxMode,
	})
}

func ClearUserCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
}

// AuthMiddleware injects user into context
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := GetUserFromSession(r)
		ctx := context.WithValue(r.Context(), UserContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireLogin redirects to login if not authenticated
func RequireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserContextKey).(*models.User)
		if user == nil {
			http.Redirect(w, r, "/login?next="+r.URL.Path, http.StatusFound)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireAdmin requires admin role
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := r.Context().Value(UserContextKey)
		if u == nil {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
		user, ok := u.(*models.User)
		if !ok || user == nil || user.Role != "admin" {
			http.Error(w, "Accès refusé", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func GetUser(r *http.Request) *models.User {
	u := r.Context().Value(UserContextKey)
	if u == nil {
		return nil
	}
	user, _ := u.(*models.User)
	return user
}
