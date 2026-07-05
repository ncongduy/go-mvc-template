//go:build integration

// auth_service_test.go: full OTP + session behavior against real Postgres and Mailpit.
package integration

import (
	"testing"
	"time"

	"github.com/ncongduy/go-mvc-template/internal/models"
	"github.com/ncongduy/go-mvc-template/internal/services"
)

func newAuthService(t *testing.T) *services.AuthService {
	t.Helper()
	return &services.AuthService{
		DB:         testDB(t),
		Mailer:     &services.SMTPMailer{Host: "localhost", Port: "1025", From: "noreply@example.com"},
		OTPTTL:     5 * time.Minute,
		SessionTTL: 24 * time.Hour,
	}
}

func TestRequestAndVerifyOTP(t *testing.T) {
	svc := newAuthService(t)
	clearMailbox(t)
	email := "login@example.com"

	if err := svc.RequestOTP(email); err != nil {
		t.Fatalf("RequestOTP: %v", err)
	}
	code := waitForOTP(t, email)

	token, err := svc.VerifyOTP(email, code)
	if err != nil {
		t.Fatalf("VerifyOTP: %v", err)
	}
	user, err := svc.UserFromToken(token)
	if err != nil {
		t.Fatalf("UserFromToken: %v", err)
	}
	if user.Email != email {
		t.Errorf("user email = %q, want %q", user.Email, email)
	}
}

func TestVerifyOTPRejectsWrongCode(t *testing.T) {
	svc := newAuthService(t)
	clearMailbox(t)
	email := "wrong@example.com"
	if err := svc.RequestOTP(email); err != nil {
		t.Fatalf("RequestOTP: %v", err)
	}
	code := waitForOTP(t, email)
	wrong := "000000"
	if wrong == code {
		wrong = "000001"
	}
	if _, err := svc.VerifyOTP(email, wrong); err != services.ErrInvalidOTP {
		t.Errorf("wrong code error = %v, want ErrInvalidOTP", err)
	}
	// correct code still works after one failed attempt
	if _, err := svc.VerifyOTP(email, code); err != nil {
		t.Errorf("correct code after failed attempt: %v", err)
	}
}

func TestVerifyOTPIsSingleUse(t *testing.T) {
	svc := newAuthService(t)
	clearMailbox(t)
	email := "once@example.com"
	if err := svc.RequestOTP(email); err != nil {
		t.Fatalf("RequestOTP: %v", err)
	}
	code := waitForOTP(t, email)
	if _, err := svc.VerifyOTP(email, code); err != nil {
		t.Fatalf("first use: %v", err)
	}
	if _, err := svc.VerifyOTP(email, code); err == nil {
		t.Error("second use of same code must fail")
	}
}

func TestVerifyOTPAttemptLimit(t *testing.T) {
	svc := newAuthService(t)
	clearMailbox(t)
	email := "brute@example.com"
	if err := svc.RequestOTP(email); err != nil {
		t.Fatalf("RequestOTP: %v", err)
	}
	code := waitForOTP(t, email)
	wrong := "000000"
	if wrong == code {
		wrong = "000001"
	}
	for i := 0; i < 5; i++ {
		svc.VerifyOTP(email, wrong)
	}
	if _, err := svc.VerifyOTP(email, code); err != services.ErrTooManyAttempts {
		t.Errorf("after 5 failures even the right code must be rejected, got %v", err)
	}
}

func TestExpiredOTPRejected(t *testing.T) {
	svc := newAuthService(t)
	svc.OTPTTL = -time.Minute // codes are born expired
	clearMailbox(t)
	email := "late@example.com"
	if err := svc.RequestOTP(email); err != nil {
		t.Fatalf("RequestOTP: %v", err)
	}
	code := waitForOTP(t, email)
	if _, err := svc.VerifyOTP(email, code); err != services.ErrInvalidOTP {
		t.Errorf("expired code error = %v, want ErrInvalidOTP", err)
	}
}

func TestRequestOTPRejectsInvalidEmail(t *testing.T) {
	svc := newAuthService(t)
	if err := svc.RequestOTP("not-an-email"); err != services.ErrInvalidEmail {
		t.Errorf("error = %v, want ErrInvalidEmail", err)
	}
}

func TestLogoutInvalidatesSession(t *testing.T) {
	svc := newAuthService(t)
	clearMailbox(t)
	email := "bye@example.com"
	if err := svc.RequestOTP(email); err != nil {
		t.Fatalf("RequestOTP: %v", err)
	}
	token, err := svc.VerifyOTP(email, waitForOTP(t, email))
	if err != nil {
		t.Fatalf("VerifyOTP: %v", err)
	}
	svc.Logout(token)
	if _, err := svc.UserFromToken(token); err == nil {
		t.Error("token must be invalid after logout")
	}
}

func TestExpiredSessionRejected(t *testing.T) {
	svc := newAuthService(t)
	svc.SessionTTL = -time.Minute // sessions are born expired
	clearMailbox(t)
	email := "stale@example.com"
	if err := svc.RequestOTP(email); err != nil {
		t.Fatalf("RequestOTP: %v", err)
	}
	token, err := svc.VerifyOTP(email, waitForOTP(t, email))
	if err != nil {
		t.Fatalf("VerifyOTP: %v", err)
	}
	if _, err := svc.UserFromToken(token); err == nil {
		t.Error("expired session must be rejected")
	}
	// and UserFromToken must delete the expired row on sight
	// (use svc.DB — calling testDB(t) again would truncate everything)
	var count int64
	svc.DB.Model(&models.Session{}).Count(&count)
	if count != 0 {
		t.Errorf("expired session should be deleted, found %d rows", count)
	}
}
