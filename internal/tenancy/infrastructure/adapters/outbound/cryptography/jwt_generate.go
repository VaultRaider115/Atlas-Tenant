package cryptography

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/application/ports/outbound"
	domainerrors "github.com/VaultRaider115/Atlas-Tenant/internal/tenancy/domain/errors"
)

const defaultTokenTTL = 24 * time.Hour

type JWT struct {
	key []byte
	ttl time.Duration
	now func() time.Time
}

type jwtHeader struct {
	Algorithm string `json:"alg"`
	Type      string `json:"typ"`
}

type jwtPayload struct {
	Subject    string `json:"sub"`
	GlobalRole string `json:"role,omitempty"`
	IssuedAt   int64  `json:"iat"`
	ExpiresAt  int64  `json:"exp"`
}

var _ outbound.TokenService = (*JWT)(nil)

func NewJWT(key []byte, ttl time.Duration) *JWT {
	keyCopy := make([]byte, len(key))
	copy(keyCopy, key)
	if ttl <= 0 {
		ttl = defaultTokenTTL
	}
	return &JWT{
		key: keyCopy,
		ttl: ttl,
		now: time.Now,
	}
}

func (j *JWT) Generate(userID, globalRole string) (string, error) {
	if userID == "" {
		return "", domainerrors.ErrInvalidToken
	}

	headerJSON, err := json.Marshal(jwtHeader{Algorithm: "HS256", Type: "JWT"})
	if err != nil {
		return "", fmt.Errorf("encode jwt header: %w", err)
	}

	now := j.now()
	payloadJSON, err := json.Marshal(jwtPayload{
		Subject:    userID,
		GlobalRole: globalRole,
		IssuedAt:   now.Unix(),
		ExpiresAt:  now.Add(j.ttl).Unix(),
	})
	if err != nil {
		return "", fmt.Errorf("encode jwt payload: %w", err)
	}

	header := base64.RawURLEncoding.EncodeToString(headerJSON)
	payload := base64.RawURLEncoding.EncodeToString(payloadJSON)
	signingInput := header + "." + payload

	return signingInput + "." + base64.RawURLEncoding.EncodeToString(j.sign(signingInput)), nil
}

func (j *JWT) Verify(token string) (outbound.TokenClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return outbound.TokenClaims{}, domainerrors.ErrInvalidToken
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return outbound.TokenClaims{}, domainerrors.ErrInvalidToken
	}
	var header jwtHeader
	if err := json.Unmarshal(headerBytes, &header); err != nil || header.Algorithm != "HS256" || header.Type != "JWT" {
		return outbound.TokenClaims{}, domainerrors.ErrInvalidToken
	}

	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return outbound.TokenClaims{}, domainerrors.ErrInvalidToken
	}
	expected := j.sign(parts[0] + "." + parts[1])
	if !hmac.Equal(signature, expected) {
		return outbound.TokenClaims{}, domainerrors.ErrInvalidToken
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return outbound.TokenClaims{}, domainerrors.ErrInvalidToken
	}
	var payload jwtPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return outbound.TokenClaims{}, domainerrors.ErrInvalidToken
	}
	if payload.Subject == "" || payload.ExpiresAt == 0 {
		return outbound.TokenClaims{}, domainerrors.ErrInvalidToken
	}

	expiresAt := time.Unix(payload.ExpiresAt, 0)
	if !j.now().Before(expiresAt) {
		return outbound.TokenClaims{}, domainerrors.ErrInvalidToken
	}

	return outbound.TokenClaims{
		UserID:     payload.Subject,
		GlobalRole: payload.GlobalRole,
		ExpiresAt:  expiresAt,
	}, nil
}

func (j *JWT) sign(data string) []byte {
	mac := hmac.New(sha256.New, j.key)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}
