// mailer_test.go: unit tests for SMTP message construction.
package services_test

import (
	"strings"
	"testing"

	"github.com/ncongduy/go-mvc-template/internal/services"
)

func TestBuildMessage(t *testing.T) {
	msg := string(services.BuildMessage("noreply@example.com", "user@example.com", "Your login code", "Code: 123456"))
	for _, want := range []string{
		"From: noreply@example.com\r\n",
		"To: user@example.com\r\n",
		"Subject: Your login code\r\n",
		"Content-Type: text/plain; charset=utf-8\r\n",
		"\r\n\r\nCode: 123456",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("message missing %q\nfull message:\n%s", want, msg)
		}
	}
}
