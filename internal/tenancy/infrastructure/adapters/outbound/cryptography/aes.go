package cryptography

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
)

// AES implements AES-256-GCM using the same storage format as Atlas-Core:
// lowercase hex of (12-byte nonce || ciphertext || tag).
type AES struct {
	gcm cipher.AEAD
}

func NewAES(key []byte) (*AES, error) {
	keyc := make([]byte, len(key))
	copy(keyc, key)

	block, err := aes.NewCipher(keyc)
	if err != nil {
		return nil, fmt.Errorf("Initialize aes error %w", err)
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("Initialize gcm error %w", err)
	}

	return &AES{
		gcm: aead,
	}, nil
}

func (a *AES) Encrypt(data []byte) ([]byte, error) {
	nonce := make([]byte, a.gcm.NonceSize())
	n, err := io.ReadFull(rand.Reader, nonce)
	if (n != len(nonce)) || (err != nil) {
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("nonce generation returned an unexpected length")
	}

	sealed := a.gcm.Seal(nil, nonce, data, nil)
	raw := make([]byte, 0, len(nonce)+len(sealed))
	raw = append(raw, nonce...)
	raw = append(raw, sealed...)

	encoded := make([]byte, hex.EncodedLen(len(raw)))
	hex.Encode(encoded, raw)
	return encoded, nil
}

func (a *AES) Decrypt(encryptedData []byte) ([]byte, error) {
	raw := make([]byte, hex.DecodedLen(len(encryptedData)))
	n, err := hex.Decode(raw, encryptedData)
	if err != nil {
		return nil, fmt.Errorf("decode ciphertext hex: %w", err)
	}
	raw = raw[:n]

	minLength := a.gcm.NonceSize() + a.gcm.Overhead()
	if len(raw) < minLength {
		return nil, fmt.Errorf("invalid ciphertext length")
	}

	nonce := raw[:a.gcm.NonceSize()]
	ciphertext := raw[a.gcm.NonceSize():]
	plaintext, err := a.gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt ciphertext: %w", err)
	}
	return plaintext, nil
}
