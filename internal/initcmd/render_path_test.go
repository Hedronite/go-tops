package initcmd

import "testing"

func TestPath0(t *testing.T) {
	cases := map[string]string{
		"golang.org/x/vuln/cmd/govulncheck": "govulncheck",
		"example.com/tool/v2":               "tool",
		"example.com/tool/v12":              "tool",
		"v2":                                "v2",
		"example.com/v":                     "v",
	}
	for in, want := range cases {
		if got := path0(in); got != want {
			t.Errorf("path0(%q) = %q, want %q", in, got, want)
		}
	}
}
