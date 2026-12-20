package cryptography

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"

	"golang.org/x/crypto/argon2"
)

type Argon2id struct {
	time    uint32
	memory  uint32
	threads uint8
	keylen  uint32
}

func NewArgon2id(time uint32, memory uint32, threads uint8, keylen uint32) *Argon2id {
	return &Argon2id{
		time:    time,
		memory:  memory,
		threads: threads,
		keylen:  keylen,
	}
}

func (a *Argon2id) Hash(password []byte) (string, error) {
	salt := make([]byte, 16)
	n, err := io.ReadFull(rand.Reader, salt)
	if (n != len(salt)) || (err != nil) {
		if err != nil {
			return "", err
		} else {
			return "", fmt.Errorf("salt generation returned an unexpected length")
		}
	}

	res := argon2.IDKey(password, salt, a.time, a.memory, a.threads, a.keylen)
	s := base64.RawStdEncoding.EncodeToString(salt)
	r := base64.RawStdEncoding.EncodeToString(res)

	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", a.memory, a.time, a.threads, s, r), nil
}

const (
	maxMemory  = 1024 * 1024 // KiB (1 GiB), ajústalo a tu servidor
	maxTime    = 10
	maxThreads = 16
	minSaltLen = 8
	minKeyLen  = 16
)

var (
	ErrInvalidHash         = errors.New("invalid argon2id hash format")
	ErrIncompatibleVersion = errors.New("incompatible argon2 version")
)

func (a *Argon2id) Validate(password []byte, encodedHash string) (bool, error) {
	// "$argon2id$v=19$m=..,t=..,p=..$salt$hash" -> ["", "argon2id", "v=19", params, salt, hash]
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, ErrInvalidHash
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return false, ErrInvalidHash
	}
	if version != argon2.Version {
		return false, ErrIncompatibleVersion
	}

	var memory, time uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil {
		return false, ErrInvalidHash
	}

	// Evita el panic de IDKey (time/threads en 0) y el consumo excesivo de recursos
	if time == 0 || time > maxTime ||
		threads == 0 || threads > maxThreads ||
		memory < 8*uint32(threads) || memory > maxMemory {
		return false, ErrInvalidHash
	}

	salt, err := base64.RawStdEncoding.Strict().DecodeString(parts[4])
	if err != nil {
		return false, ErrInvalidHash
	}
	want, err := base64.RawStdEncoding.Strict().DecodeString(parts[5])
	if err != nil {
		return false, ErrInvalidHash
	}

	// Evita que un hash vacío valide cualquier contraseña
	if len(salt) < minSaltLen || len(want) < minKeyLen {
		return false, ErrInvalidHash
	}

	got := argon2.IDKey(password, salt, time, memory, threads, uint32(len(want)))

	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
