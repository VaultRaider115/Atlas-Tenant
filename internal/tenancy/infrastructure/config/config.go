package config

import (
	"encoding/hex"
	"fmt"
	"os"
)

type Config struct {
	AESKey      []byte
	HMACKey     []byte
	URIPostgres string
}

func Load() (*Config, error) {
	aes := os.Getenv("AES_KEY")

	if aes == "" {
		return nil, fmt.Errorf("missing required environment variable: AES_KEY")
	}

	hmac := os.Getenv("HMAC_KEY")

	if hmac == "" {
		return nil, fmt.Errorf("missing required environment variable: HMAC_KEY")
	}

	db := os.Getenv("DATABASE_URL")

	if db == "" {
		return nil, fmt.Errorf("missing required environment variable: DATABASE_URL")
	}

	resAes, err := hex.DecodeString(aes)
	if err != nil {
		return nil, err
	}

	if len(resAes) != 32 {
		return nil, fmt.Errorf("AES_KEY must be exactly 32 bytes, error %w", err)
	}

	resHmac, err := hex.DecodeString(hmac)
	if err != nil {
		return nil, err
	}

	if len(resHmac) != 32 {
		return nil, fmt.Errorf("HMAC_KEY must be exactly 32 bytes, error %w", err)
	}

	return &Config{
		AESKey:      resAes,
		HMACKey:     resHmac,
		URIPostgres: db,
	}, nil
}
