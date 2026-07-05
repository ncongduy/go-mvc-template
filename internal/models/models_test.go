// models_test.go: unit tests for pure model helpers (no database).
package models_test

import (
	"testing"
	"time"

	"github.com/ncongduy/go-mvc-template/internal/models"
)

func TestOTPExpired(t *testing.T) {
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	otp := models.OTP{ExpiresAt: now.Add(5 * time.Minute)}
	if otp.Expired(now) {
		t.Error("OTP should not be expired before ExpiresAt")
	}
	if otp.Expired(now.Add(5*time.Minute + time.Second)) {
		// expired one second AFTER expiry
	} else {
		t.Error("OTP should be expired after ExpiresAt")
	}
}

func TestSessionExpired(t *testing.T) {
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	s := models.Session{ExpiresAt: now.Add(24 * time.Hour)}
	if s.Expired(now) {
		t.Error("session should be valid before expiry")
	}
	if !s.Expired(now.Add(25 * time.Hour)) {
		t.Error("session should be expired after expiry")
	}
}

func TestAllListsEveryModel(t *testing.T) {
	if got := len(models.All()); got != 3 {
		t.Errorf("All() returned %d models, want 3 (User, OTP, Session)", got)
	}
}
