package outbound

type PasswordHasher interface {
	Hash(password []byte) (string, error)
	Validate(password []byte, encodedHash string) (bool, error)
}
