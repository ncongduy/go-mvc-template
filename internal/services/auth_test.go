// auth_test.go: unit tests for pure auth helpers (OTP generation, token hashing).
package services_test

import (
	"testing"

	"github.com/ncongduy/go-mvc-template/internal/services"
)

func TestGenerateOTP(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		code, err := services.GenerateOTP()
		if err != nil {
			t.Fatalf("GenerateOTP: %v", err)
		}
		if len(code) != 6 {
			t.Fatalf("code %q has length %d, want 6", code, len(code))
		}
		for _, r := range code {
			if r < '0' || r > '9' {
				t.Fatalf("code %q contains non-digit", code)
			}
		}
		seen[code] = true
	}
	if len(seen) < 100 {
		t.Errorf("only %d distinct codes in 200 draws — randomness looks broken", len(seen))
	}
}

func TestHashToken(t *testing.T) {
	a, b := services.HashToken("secret"), services.HashToken("secret")
	if a != b {
		t.Error("HashToken must be deterministic")
	}
	if len(a) != 64 {
		t.Errorf("hash length = %d, want 64 hex chars (SHA-256)", len(a))
	}
	if services.HashToken("secret") == services.HashToken("secret2") {
		t.Error("different inputs must hash differently")
	}
}

func TestNewSessionToken(t *testing.T) {
	a, err := services.NewSessionToken()
	if err != nil {
		t.Fatalf("NewSessionToken: %v", err)
	}
	b, _ := services.NewSessionToken()
	if len(a) != 64 {
		t.Errorf("token length = %d, want 64 hex chars (32 bytes)", len(a))
	}
	if a == b {
		t.Error("two tokens must differ")
	}
}
