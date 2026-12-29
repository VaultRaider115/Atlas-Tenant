package valueobjects

import "testing"

func TestIsSuperAdminRole(t *testing.T) {
	cases := []struct {
		role string
		want bool
	}{
		{"superadmin", true},
		{"SuperAdmin", true},
		{"admin", true},
		{"cliente", false},
		{"", false},
	}

	for _, c := range cases {
		if got := IsSuperAdminRole(c.role); got != c.want {
			t.Errorf("IsSuperAdminRole(%q) = %v, want %v", c.role, got, c.want)
		}
	}
}
