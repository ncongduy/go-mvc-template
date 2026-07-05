// Package app wires config, database, services, views, and controllers into a single http.Handler.
// The route table below is THE authoritative list of endpoints (docs/reference/routes.md is generated from it).
package app

import (
	"fmt"
	"net/http"

	"github.com/ncongduy/go-mvc-template/internal/config"
	"github.com/ncongduy/go-mvc-template/internal/controllers"
	"github.com/ncongduy/go-mvc-template/internal/database"
	"github.com/ncongduy/go-mvc-template/internal/middleware"
	"github.com/ncongduy/go-mvc-template/internal/services"
	"github.com/ncongduy/go-mvc-template/internal/views"
)

// New builds the fully-wired application handler. main.go and integration tests both start here.
func New(cfg config.Config) (http.Handler, error) {
	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	renderer, err := views.New()
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}

	mailer := &services.SMTPMailer{
		Host: cfg.SMTPHost, Port: cfg.SMTPPort, From: cfg.SMTPFrom,
		Username: cfg.SMTPUsername, Password: cfg.SMTPPassword,
	}
	auth := &services.AuthService{DB: db, Mailer: mailer, OTPTTL: cfg.OTPTTL, SessionTTL: cfg.SessionTTL}

	authC := &controllers.AuthController{Auth: auth, Renderer: renderer, SessionTTL: cfg.SessionTTL, SecureCookie: cfg.SecureCookie}
	homeC := &controllers.HomeController{Renderer: renderer}

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(views.StaticFS())))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	mux.Handle("GET /{$}", middleware.LoadUser(auth, http.HandlerFunc(homeC.Index)))
	mux.Handle("GET /login", middleware.LoadUser(auth, http.HandlerFunc(authC.LoginPage)))
	mux.HandleFunc("POST /api/login", authC.RequestOTP)
	mux.HandleFunc("POST /api/verify", authC.Verify)
	mux.HandleFunc("POST /logout", authC.Logout)
	mux.Handle("GET /dashboard", middleware.RequireAuth(auth, http.HandlerFunc(homeC.Dashboard)))
	return mux, nil
}
