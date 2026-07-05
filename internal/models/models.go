// Package models defines the GORM data models — the M in MVC.
package models

import "time"

// User is an account identified solely by email (passwordless auth).
type User struct {
	ID        uint   `gorm:"primaryKey"`
	Email     string `gorm:"uniqueIndex;not null"`
	CreatedAt time.Time
}

// OTP is a pending one-time login code. The code itself is never stored — only its SHA-256 hash.
type OTP struct {
	ID        uint      `gorm:"primaryKey"`
	Email     string    `gorm:"index;not null"`
	CodeHash  string    `gorm:"not null"`
	ExpiresAt time.Time `gorm:"not null"`
	Attempts  int       `gorm:"not null;default:0"`
	CreatedAt time.Time
}

// Expired reports whether the OTP is past its expiry at instant now.
func (o OTP) Expired(now time.Time) bool { return now.After(o.ExpiresAt) }

// Session is a server-side login session. The cookie carries the raw token; the DB stores its hash.
type Session struct {
	ID        uint   `gorm:"primaryKey"`
	TokenHash string `gorm:"uniqueIndex;not null"`
	UserID    uint   `gorm:"index;not null"`
	User      User
	ExpiresAt time.Time `gorm:"not null"`
	CreatedAt time.Time
}

// Expired reports whether the session is past its expiry at instant now.
func (s Session) Expired(now time.Time) bool { return now.After(s.ExpiresAt) }

// All returns every model for database.AutoMigrate. Extend when adding models.
func All() []any { return []any{&User{}, &OTP{}, &Session{}} }
