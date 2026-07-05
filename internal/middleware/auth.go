// Package middleware provides session-cookie authentication middleware for HTTP handlers.
package middleware

import (
	"context"
	"net/http"

	"github.com/ncongduy/go-mvc-template/internal/models"
	"github.com/ncongduy/go-mvc-template/internal/services"
)

type contextKey struct{}

var userKey contextKey

// LoadUser resolves the session cookie into a user (if valid) and stores it in the request
// context. It never blocks the request — use it on public pages so the nav can show login state.
func LoadUser(auth *services.AuthService, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cookie, err := r.Cookie("session"); err == nil {
			if user, err := auth.UserFromToken(cookie.Value); err == nil {
				r = r.WithContext(context.WithValue(r.Context(), userKey, user))
			}
		}
		next.ServeHTTP(w, r)
	})
}

// RequireAuth is LoadUser plus a redirect to /login when there is no valid session.
func RequireAuth(auth *services.AuthService, next http.Handler) http.Handler {
	return LoadUser(auth, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if UserFrom(r.Context()) == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	}))
}

// UserFrom returns the logged-in user stored by LoadUser/RequireAuth, or nil.
func UserFrom(ctx context.Context) *models.User {
	u, _ := ctx.Value(userKey).(*models.User)
	return u
}
