// auth.go: passwordless authentication — email OTP issuance/verification and session lifecycle.
package services

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net/mail"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/ncongduy/go-mvc-template/internal/models"
)

// Sentinel errors mapped to HTTP statuses by the auth controller.
var (
	ErrInvalidEmail    = errors.New("invalid email address")
	ErrInvalidOTP      = errors.New("invalid or expired code")
	ErrTooManyAttempts = errors.New("too many attempts, request a new code")
)

const maxOTPAttempts = 5

// AuthService implements the OTP login flow and DB-backed sessions.
type AuthService struct {
	DB         *gorm.DB
	Mailer     Mailer
	OTPTTL     time.Duration
	SessionTTL time.Duration
}

// RequestOTP generates a fresh code for email, stores its hash, and mails the code.
// Any previous pending OTP for the email is invalidated (one active code per email).
func (s *AuthService) RequestOTP(email string) error {
	addr, err := mail.ParseAddress(strings.TrimSpace(email))
	if err != nil {
		return ErrInvalidEmail
	}
	email = strings.ToLower(addr.Address)

	code, err := GenerateOTP()
	if err != nil {
		return fmt.Errorf("generate otp: %w", err)
	}
	if err := s.DB.Where("email = ?", email).Delete(&models.OTP{}).Error; err != nil {
		return fmt.Errorf("clear previous otp: %w", err)
	}
	otp := models.OTP{Email: email, CodeHash: HashToken(code), ExpiresAt: time.Now().Add(s.OTPTTL)}
	if err := s.DB.Create(&otp).Error; err != nil {
		return fmt.Errorf("store otp: %w", err)
	}
	body := fmt.Sprintf("Your login code is %s. It expires in %d minutes.", code, int(s.OTPTTL.Minutes()))
	return s.Mailer.Send(email, "Your login code", body)
}

// VerifyOTP checks the code, creates the user on first login, and returns a raw session token.
func (s *AuthService) VerifyOTP(email, code string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var otp models.OTP
	if err := s.DB.Where("email = ?", email).Order("created_at DESC").First(&otp).Error; err != nil {
		return "", ErrInvalidOTP
	}
	if otp.Expired(time.Now()) {
		return "", ErrInvalidOTP
	}
	if otp.Attempts >= maxOTPAttempts {
		return "", ErrTooManyAttempts
	}
	if HashToken(strings.TrimSpace(code)) != otp.CodeHash {
		s.DB.Model(&otp).Update("attempts", otp.Attempts+1)
		return "", ErrInvalidOTP
	}
	s.DB.Delete(&otp) // single use

	var user models.User
	if err := s.DB.Where(models.User{Email: email}).FirstOrCreate(&user).Error; err != nil {
		return "", fmt.Errorf("find or create user: %w", err)
	}
	token, err := NewSessionToken()
	if err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	sess := models.Session{TokenHash: HashToken(token), UserID: user.ID, ExpiresAt: time.Now().Add(s.SessionTTL)}
	if err := s.DB.Create(&sess).Error; err != nil {
		return "", fmt.Errorf("store session: %w", err)
	}
	return token, nil
}

// UserFromToken resolves a raw cookie token to a user; expired sessions are deleted on sight.
func (s *AuthService) UserFromToken(token string) (*models.User, error) {
	var sess models.Session
	if err := s.DB.Preload("User").Where("token_hash = ?", HashToken(token)).First(&sess).Error; err != nil {
		return nil, err
	}
	if sess.Expired(time.Now()) {
		s.DB.Delete(&sess)
		return nil, errors.New("session expired")
	}
	return &sess.User, nil
}

// Logout deletes the session identified by the raw token. Unknown tokens are a no-op.
func (s *AuthService) Logout(token string) {
	s.DB.Where("token_hash = ?", HashToken(token)).Delete(&models.Session{})
}

// GenerateOTP returns a uniformly random 6-digit code using crypto/rand.
func GenerateOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// NewSessionToken returns 32 random bytes hex-encoded (64 chars).
func NewSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// HashToken returns the SHA-256 hex digest of s. Used for both OTP codes and session tokens at rest.
func HashToken(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
