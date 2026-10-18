package handlers

import (
	"context"
	"net/http"
	"strings"

	"linkding-go/internal/database"
	"linkding-go/internal/models"
)

type contextKey string

const UserContextKey contextKey = "user"

type AuthMiddleware struct {
	db *database.DB
}

func NewAuthMiddleware(db *database.DB) *AuthMiddleware {
	return &AuthMiddleware{db: db}
}

// RequireAuth ensures that requests have a valid API Token or session cookie
func (a *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := a.extractUser(r)
		if user == nil {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"detail":"Authentication credentials were not provided."}`))
				return
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		ctx := context.WithValue(r.Context(), UserContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (a *AuthMiddleware) extractUser(r *http.Request) *models.User {
	// 1. Check Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 {
			prefix := strings.ToLower(parts[0])
			if prefix == "token" || prefix == "bearer" {
				token := strings.TrimSpace(parts[1])
				user, err := a.db.AuthenticateToken(token)
				if err == nil && user != nil {
					return user
				}
			}
		}
	}

	// 2. Check query param for token (convenience for bookmarklets / feeds)
	if token := r.URL.Query().Get("token"); token != "" {
		user, err := a.db.AuthenticateToken(token)
		if err == nil && user != nil {
			return user
		}
	}

	// 3. Check Session Cookie
	cookie, err := r.Cookie("ld_session")
	if err == nil && cookie.Value != "" {
		user, err := a.db.AuthenticateToken(cookie.Value)
		if err == nil && user != nil {
			return user
		}
	}

	return nil
}

func GetUser(r *http.Request) *models.User {
	if val := r.Context().Value(UserContextKey); val != nil {
		if u, ok := val.(*models.User); ok {
			return u
		}
	}
	return nil
}

