package valueobjects

import (
	"strings"
	"testing"
)

func TestNewPassword(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid", "Ade12345@3023ef", false},
		{"short", "a123b123", true},
		{"long", strings.Repeat("a", 129), true},
		{"invalid utf8", "\xff" + strings.Repeat("a", 15), true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := NewPassword(c.input)
			if (err != nil) != c.wantErr {
				t.Errorf("NewPassword(%q) error = %v, wantErr %v", c.input, err, c.wantErr)
			}
		})
	}
}
