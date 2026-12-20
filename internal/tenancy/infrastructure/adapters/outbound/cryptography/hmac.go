package cryptography

import (
	"crypto/hmac"
	"crypto/sha256"
)

type HMAC struct {
	key []byte
}

func NewHMAC(key []byte) *HMAC {
	keyc := make([]byte, len(key))
	copy(keyc, key)
	return &HMAC{
		key: keyc,
	}
}

func (h *HMAC) Generate(data []byte) []byte {
	digest := hmac.New(sha256.New, h.key)
	digest.Write(data)
	res := digest.Sum(nil)
	return res
}
