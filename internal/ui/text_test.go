package appui

import "testing"

func TestUTF16ToByte(t *testing.T) {
	const text = "a😀b"
	cases := []struct {
		u16  int
		want int
	}{
		{0, 0},
		{1, 1},
		{3, 5},
		{4, 6},
		{99, len(text)},
	}
	for _, c := range cases {
		if got := utf16ToByte(text, c.u16); got != c.want {
			t.Fatalf("utf16ToByte(%q, %d) = %d, want %d", text, c.u16, got, c.want)
		}
	}
}

func TestPhoneValidation(t *testing.T) {
	good := []string{"+15551234567", "+8613800138000", "+44 20 7946 0958"}
	for _, phone := range good {
		if got := normalizePhone(phone); !validPhone(got) {
			t.Fatalf("validPhone(%q) = false (normalized %q)", phone, got)
		}
	}
	if validPhone("+123") || validPhone("12345678") || validPhone("+1x34567") {
		t.Fatal("invalid phone accepted")
	}
}
