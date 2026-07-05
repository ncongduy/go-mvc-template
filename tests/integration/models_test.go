//go:build integration

// models_test.go: verifies migrations and DB constraints for all models.
package integration

import (
	"testing"
	"time"

	"github.com/ncongduy/go-mvc-template/internal/models"
)

func TestUserEmailUnique(t *testing.T) {
	db := testDB(t)
	if err := db.Create(&models.User{Email: "dup@example.com"}).Error; err != nil {
		t.Fatalf("first insert: %v", err)
	}
	if err := db.Create(&models.User{Email: "dup@example.com"}).Error; err == nil {
		t.Fatal("second insert with same email should violate unique index")
	}
}

func TestSessionBelongsToUser(t *testing.T) {
	db := testDB(t)
	user := models.User{Email: "owner@example.com"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	sess := models.Session{TokenHash: "abc123", UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}
	if err := db.Create(&sess).Error; err != nil {
		t.Fatalf("create session: %v", err)
	}
	var loaded models.Session
	if err := db.Preload("User").First(&loaded, sess.ID).Error; err != nil {
		t.Fatalf("load session: %v", err)
	}
	if loaded.User.Email != "owner@example.com" {
		t.Errorf("preloaded user email = %q, want owner@example.com", loaded.User.Email)
	}
}
