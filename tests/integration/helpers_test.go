//go:build integration

// helpers_test.go: shared setup for integration tests (real Postgres via docker compose).
package integration

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/ncongduy/go-mvc-template/internal/database"
)

// testDatabaseURL points at the app_test database created by scripts/create-test-db.sql.
func testDatabaseURL() string {
	if v := os.Getenv("TEST_DATABASE_URL"); v != "" {
		return v
	}
	return "postgres://app:app@localhost:5432/app_test?sslmode=disable"
}

// testDB opens the test database and truncates all tables for a clean slate.
func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := database.Open(testDatabaseURL())
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	for _, table := range []string{"sessions", "otps", "users"} {
		db.Exec("TRUNCATE TABLE " + table + " RESTART IDENTITY CASCADE")
	}
	return db
}

// mailpitURL returns the Mailpit HTTP API base (docker compose exposes 8025).
func mailpitURL() string {
	if v := os.Getenv("MAILPIT_URL"); v != "" {
		return v
	}
	return "http://localhost:8025"
}

// clearMailbox deletes all messages in Mailpit so tests start clean.
func clearMailbox(t *testing.T) {
	t.Helper()
	req, err := http.NewRequest(http.MethodDelete, mailpitURL()+"/api/v1/messages", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("clear mailbox: %v", err)
	}
	resp.Body.Close()
}

// waitForOTP polls Mailpit until an email for the address arrives, then extracts the 6-digit code.
func waitForOTP(t *testing.T, email string) string {
	t.Helper()
	re := regexp.MustCompile(`\b(\d{6})\b`)
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(mailpitURL() + "/api/v1/search?query=" + url.QueryEscape("to:"+email))
		if err != nil {
			t.Fatalf("search mailpit: %v", err)
		}
		var list struct {
			Messages []struct{ ID string }
		}
		err = json.NewDecoder(resp.Body).Decode(&list)
		resp.Body.Close()
		if err == nil && len(list.Messages) > 0 {
			resp2, err := http.Get(mailpitURL() + "/api/v1/message/" + list.Messages[0].ID)
			if err != nil {
				t.Fatalf("fetch message: %v", err)
			}
			var msg struct{ Text string }
			err = json.NewDecoder(resp2.Body).Decode(&msg)
			resp2.Body.Close()
			if err == nil {
				if m := re.FindStringSubmatch(msg.Text); m != nil {
					return m[1]
				}
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("no OTP email received for %s within 10s", email)
	return ""
}
