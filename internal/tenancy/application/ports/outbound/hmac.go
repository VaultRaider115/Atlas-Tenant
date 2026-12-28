package outbound

type HMAC interface {
	Generate(data []byte) []byte
}
