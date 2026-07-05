// auth.go: login page, OTP request/verify JSON endpoints, and logout.
package controllers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/ncongduy/go-mvc-template/internal/middleware"
	"github.com/ncongduy/go-mvc-template/internal/services"
	"github.com/ncongduy/go-mvc-template/internal/views"
)

// AuthController serves the login flow.
type AuthController struct {
	Auth         *services.AuthService
	Renderer     *views.Renderer
	SessionTTL   time.Duration
	SecureCookie bool
}

// LoginPage renders the email + OTP form. Logged-in users are sent to the dashboard.
func (c *AuthController) LoginPage(w http.ResponseWriter, r *http.Request) {
	if middleware.UserFrom(r.Context()) != nil {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	if err := c.Renderer.Render(w, "login.html", views.PageData{Title: "Log in"}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// RequestOTP handles POST /api/login {"email": "..."} — sends a code to the address.
func (c *AuthController) RequestOTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	switch err := c.Auth.RequestOTP(req.Email); {
	case errors.Is(err, services.ErrInvalidEmail):
		writeJSONError(w, http.StatusBadRequest, "enter a valid email address")
	case err != nil:
		writeJSONError(w, http.StatusInternalServerError, "could not send the code, try again")
	default:
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}

// Verify handles POST /api/verify {"email": "...", "code": "..."} — sets the session cookie.
func (c *AuthController) Verify(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	token, err := c.Auth.VerifyOTP(req.Email, req.Code)
	switch {
	case errors.Is(err, services.ErrTooManyAttempts):
		writeJSONError(w, http.StatusUnauthorized, err.Error())
		return
	case err != nil:
		writeJSONError(w, http.StatusUnauthorized, "invalid or expired code")
		return
	}
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure is intentionally driven by cfg.SecureCookie (false only in local dev)
		Name:     "session",
		Value:    token,
		Path:     "/",
		MaxAge:   int(c.SessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   c.SecureCookie,
		SameSite: http.SameSiteLaxMode,
	})
	writeJSON(w, http.StatusOK, map[string]string{"redirect": "/dashboard"})
}

// Logout handles POST /logout — deletes the session and clears the cookie.
func (c *AuthController) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("session"); err == nil {
		c.Auth.Logout(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure is intentionally driven by cfg.SecureCookie (false only in local dev)
		Name: "session", Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: c.SecureCookie, SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
