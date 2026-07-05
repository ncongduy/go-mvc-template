//go:build integration

// mailer_test.go: sends real mail through Mailpit's SMTP and reads it back via its API.
package integration

import (
	"testing"

	"github.com/ncongduy/go-mvc-template/internal/services"
)

func TestSMTPMailerDeliversThroughMailpit(t *testing.T) {
	clearMailbox(t)
	m := &services.SMTPMailer{Host: "localhost", Port: "1025", From: "noreply@example.com"}
	if err := m.Send("rcpt@example.com", "Your login code", "Your login code is 424242."); err != nil {
		t.Fatalf("send: %v", err)
	}
	if code := waitForOTP(t, "rcpt@example.com"); code != "424242" {
		t.Errorf("extracted code = %q, want 424242", code)
	}
}
