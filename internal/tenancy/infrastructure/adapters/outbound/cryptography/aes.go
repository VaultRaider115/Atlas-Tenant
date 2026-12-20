package cryptography

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
)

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
		} else {
			return nil, fmt.Errorf("nonce generation returned an unexpected length")
		}
	}
	dataReturn := make([]byte, len(nonce), len(nonce)+len(data)+a.gcm.Overhead())
	copy(dataReturn, nonce)
	dataReturn = a.gcm.Seal(dataReturn, nonce, data, nil)
	return dataReturn, nil
}

func (a *AES) Decrypt(encryptedData []byte) ([]byte, error) {
	minLength := a.gcm.NonceSize() + a.gcm.Overhead()
	if len(encryptedData) < minLength {
		return nil, fmt.Errorf("invalid ciphertext length")
	}

	nonce := encryptedData[:a.gcm.NonceSize()]
	ciphertext := encryptedData[a.gcm.NonceSize():]
	plaintext, err := a.gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt ciphertext: %w", err)
	}
	return plaintext, nil
}
