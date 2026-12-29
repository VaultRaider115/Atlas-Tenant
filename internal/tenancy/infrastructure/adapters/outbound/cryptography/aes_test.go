package cryptography

import (
	"encoding/hex"
	"testing"
)

func TestAESHexRoundTrip(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	aesCipher, err := NewAES(key)
	if err != nil {
		t.Fatalf("NewAES returned error: %v", err)
	}

	plaintext := []byte("user@example.com")
	encrypted, err := aesCipher.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt returned error: %v", err)
	}
	if _, err := hex.DecodeString(string(encrypted)); err != nil {
		t.Fatalf("ciphertext is not valid hex: %v", err)
	}

	decrypted, err := aesCipher.Decrypt(encrypted)
	if err != nil {
		t.Fatalf("Decrypt returned error: %v", err)
	}
	if string(decrypted) != string(plaintext) {
		t.Errorf("Decrypt = %q, want %q", decrypted, plaintext)
	}
}
