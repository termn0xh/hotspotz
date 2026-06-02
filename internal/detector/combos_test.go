package detector

import (
	"testing"
)

func TestParseIwListCombos(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want bool
	}{
		{
			name: "AP+STA single line",
			raw: `	valid interface combinations:
		 * #{ managed } <= 1, #{ AP } <= 1, total <= 2
`,
			want: true,
		},
		{
			name: "AP+STA multi-line continuation",
			raw: `	valid interface combinations:
		 * #{ managed } <= 1, #{ AP, mesh point, P2P-GO } <= 1, #{ P2P-client } <= 1,
		   total <= 3, #channels <= 1
`,
			want: true,
		},
		{
			name: "managed and AP in separate combos — not supported",
			raw: `	valid interface combinations:
		 * #{ managed } <= 1
		 * #{ AP } <= 1
`,
			want: false,
		},
		{
			name: "no combinations section",
			raw:  "Wiphy phy0\n",
			want: false,
		},
		{
			name: "multi-phy one supporting",
			raw: `Wiphy phy0
	valid interface combinations:
		 * #{ managed } <= 1
Wiphy phy1
	valid interface combinations:
		 * #{ managed } <= 1, #{ AP } <= 1
`,
			want: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := parseIwListCombos(tc.raw)
			if got != tc.want {
				t.Errorf("parseIwListCombos() = %v, want %v", got, tc.want)
			}
		})
	}
}
