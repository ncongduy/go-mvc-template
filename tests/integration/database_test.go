//go:build integration

// database_test.go: verifies the database package connects and migrates against real Postgres.
package integration

import "testing"

func TestDatabaseOpen(t *testing.T) {
	db := testDB(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("unwrap sql.DB: %v", err)
	}
	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("ping: %v", err)
	}
}
