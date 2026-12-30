package tg

import "testing"

func TestBusinessSlug(t *testing.T) {
	cases := map[string]string{
		"https://t.me/m/abc":    "abc",
		"https://t.me/m/abc/":   "abc",
		"tg://m?slug=foo":       "foo",
		"https://t.me/business": "business",
		"":                      "",
	}
	for input, want := range cases {
		if got := businessSlug(input); got != want {
			t.Errorf("businessSlug(%q) = %q, want %q", input, got, want)
		}
	}
}
