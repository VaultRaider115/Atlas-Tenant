package valueobjects

import (
	"testing"
)

func TestNewEmail(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid", "username@gmail.com", false},
		{"void", "", true},
		{"without @", "usuario.ejemplohotmail.com", true},
		{"without domain", "test@", true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := NewEmail(c.input)
			if (err != nil) != c.wantErr {
				t.Errorf("NewEmail(%q) error = %v, wantErr %v", c.input, err, c.wantErr)
			}
		})
	}
}
