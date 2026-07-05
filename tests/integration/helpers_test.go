//go:build integration

// helpers_test.go: shared setup for integration tests (real Postgres via docker compose).
package integration

import (
	"os"
	"testing"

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
