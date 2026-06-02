package detector

import "testing"

func TestHWMode(t *testing.T) {
	cases := []struct {
		ch   int
		want string
	}{
		{1, "g"},
		{6, "g"},
		{14, "g"},
		{36, "a"},
		{149, "a"},
		{0, ""},
		{-1, ""},
	}
	for _, tc := range cases {
		got := HWMode(tc.ch)
		if got != tc.want {
			t.Errorf("HWMode(%d) = %q, want %q", tc.ch, got, tc.want)
		}
	}
}
