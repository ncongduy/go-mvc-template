// Package config loads application configuration from environment variables with sane defaults.
package config

import (
	"os"
	"time"
)

// Config holds all runtime configuration. Populate via Load; never read os.Getenv elsewhere.
type Config struct {
	Port         string
	DatabaseURL  string
	SMTPHost     string
	SMTPPort     string
	SMTPFrom     string
	SMTPUsername string
	SMTPPassword string
	SessionTTL   time.Duration
	OTPTTL       time.Duration
	SecureCookie bool
}

// Load reads configuration from the environment, falling back to development defaults.
func Load() Config {
	return Config{
		Port:         getenv("PORT", "8080"),
		DatabaseURL:  getenv("DATABASE_URL", "postgres://app:app@localhost:5432/app?sslmode=disable"),
		SMTPHost:     getenv("SMTP_HOST", "localhost"),
		SMTPPort:     getenv("SMTP_PORT", "1025"),
		SMTPFrom:     getenv("SMTP_FROM", "noreply@example.com"),
		SMTPUsername: os.Getenv("SMTP_USERNAME"),
		SMTPPassword: os.Getenv("SMTP_PASSWORD"),
		SessionTTL:   getdur("SESSION_TTL", 24*time.Hour),
		OTPTTL:       getdur("OTP_TTL", 5*time.Minute),
		SecureCookie: os.Getenv("SECURE_COOKIE") == "true",
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getdur(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
