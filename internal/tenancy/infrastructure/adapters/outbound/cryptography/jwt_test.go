package cryptography

import (
	"testing"
	"time"
)

func TestJWTGenerateAndVerify(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	tokenService := NewJWT(key, time.Hour)

	token, err := tokenService.Generate("user-1", "role-1")
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	claims, err := tokenService.Verify(token)
	if err != nil {
		t.Fatalf("Verify returned error: %v", err)
	}
	if claims.UserID != "user-1" {
		t.Errorf("UserID = %q, want %q", claims.UserID, "user-1")
	}
	if claims.GlobalRole != "role-1" {
		t.Errorf("GlobalRole = %q, want %q", claims.GlobalRole, "role-1")
	}
}

func TestJWTVerifyRejectsInvalidToken(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	tokenService := NewJWT(key, time.Hour)

	token, err := tokenService.Generate("user-1", "role-1")
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	otherKeyService := NewJWT([]byte("fedcba9876543210fedcba9876543210"), time.Hour)
	if _, err := otherKeyService.Verify(token); err == nil {
		t.Error("Verify with a different key should fail")
	}

	if _, err := tokenService.Verify(token + "tampered"); err == nil {
		t.Error("Verify with a modified token should fail")
	}
}

func TestJWTVerifyRejectsExpiredToken(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	tokenService := NewJWT(key, time.Minute)
	tokenService.now = func() time.Time { return time.Unix(1_000, 0) }

	token, err := tokenService.Generate("user-1", "role-1")
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	tokenService.now = func() time.Time { return time.Unix(1_000+60, 0) }
	if _, err := tokenService.Verify(token); err == nil {
		t.Error("Verify of an expired token should fail")
	}
}
