// config_test.go: unit tests for environment-based configuration loading.
package config_test

import (
	"testing"
	"time"

	"github.com/ncongduy/go-mvc-template/internal/config"
)

func TestLoadDefaults(t *testing.T) {
	cfg := config.Load()
	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want %q", cfg.Port, "8080")
	}
	if cfg.DatabaseURL != "postgres://app:app@localhost:5432/app?sslmode=disable" { //nolint:gosec // dev-default connection string, not a real credential
		t.Errorf("DatabaseURL = %q", cfg.DatabaseURL)
	}
	if cfg.SessionTTL != 24*time.Hour {
		t.Errorf("SessionTTL = %v, want 24h", cfg.SessionTTL)
	}
	if cfg.OTPTTL != 5*time.Minute {
		t.Errorf("OTPTTL = %v, want 5m", cfg.OTPTTL)
	}
	if cfg.SecureCookie {
		t.Error("SecureCookie should default to false")
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("PORT", "9999")
	t.Setenv("SESSION_TTL", "1h")
	t.Setenv("SECURE_COOKIE", "true")
	cfg := config.Load()
	if cfg.Port != "9999" {
		t.Errorf("Port = %q, want %q", cfg.Port, "9999")
	}
	if cfg.SessionTTL != time.Hour {
		t.Errorf("SessionTTL = %v, want 1h", cfg.SessionTTL)
	}
	if !cfg.SecureCookie {
		t.Error("SecureCookie should be true")
	}
}

func TestLoadInvalidDurationFallsBack(t *testing.T) {
	t.Setenv("OTP_TTL", "not-a-duration")
	cfg := config.Load()
	if cfg.OTPTTL != 5*time.Minute {
		t.Errorf("OTPTTL = %v, want fallback 5m", cfg.OTPTTL)
	}
}
