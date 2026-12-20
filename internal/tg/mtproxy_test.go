package tg

import (
	"encoding/base64"
	"testing"
)

func TestParseMTProxy(t *testing.T) {
	simple := "0123456789abcdef0123456789abcdef"
	proxy, err := ParseMTProxy("proxy.example", 0, simple)
	if err != nil {
		t.Fatal(err)
	}
	if proxy.Addr != "proxy.example:443" || len(proxy.Secret) != 16 {
		t.Fatalf("simple proxy = %+v", proxy)
	}
	secured, err := ParseMTProxy("proxy.example", 8443, "dd"+simple)
	if err != nil {
		t.Fatal(err)
	}
	if secured.Addr != "proxy.example:8443" || len(secured.Secret) != 17 || secured.Secret[0] != 0xdd {
		t.Fatalf("secured proxy = %+v", secured)
	}
	base := base64.StdEncoding.EncodeToString(secured.Secret)
	fromBase64, err := ParseMTProxy("proxy.example:443", 0, base)
	if err != nil {
		t.Fatal(err)
	}
	if fromBase64.Addr != "proxy.example:443" || string(fromBase64.Secret) != string(secured.Secret) {
		t.Fatalf("base64 proxy = %+v", fromBase64)
	}
	if _, err := ParseMTProxy("", 443, simple); err == nil {
		t.Fatal("empty host accepted")
	}
	if _, err := ParseMTProxy("proxy.example", 443, "not-a-secret"); err == nil {
		t.Fatal("invalid secret accepted")
	}
}
