package system

import (
	"bufio"
	"context"
	"image"
	"image/color"
	"image/draw"
	"io"
	"net"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"rsc.io/qr"
)

func TestFromEnvironment(t *testing.T) {
	env := map[string]string{
		"ALL_PROXY": "socks5://user:secret@127.0.0.1:1080",
		"NO_PROXY":  "localhost, .local",
	}
	p := fromEnvironment(func(key string) string { return env[key] })
	if p == nil || p.URL.Scheme != "socks5" || p.URL.Host != "127.0.0.1:1080" {
		t.Fatalf("proxy = %+v", p)
	}
	if strings.Contains(p.Display(), "secret") {
		t.Fatalf("display leaks password: %s", p.Display())
	}
	if !p.bypass("localhost:443") || !p.bypass("host.local:443") || p.bypass("telegram.org:443") {
		t.Fatal("NO_PROXY matching is wrong")
	}
}

func TestFromEnvironmentFallsBack(t *testing.T) {
	env := map[string]string{
		"HTTPS_PROXY": "http://127.0.0.1:7890",
	}
	p := fromEnvironment(func(key string) string { return env[key] })
	if p == nil || p.URL.Scheme != "http" || p.URL.Host != "127.0.0.1:7890" {
		t.Fatalf("proxy = %+v", p)
	}
}

func TestParseProxyURL(t *testing.T) {
	cases := []struct {
		raw    string
		scheme string
		host   string
	}{
		{"socks5://127.0.0.1:7899", "socks5", "127.0.0.1:7899"},
		{"socks5h://127.0.0.1:7899", "socks5", "127.0.0.1:7899"},
		{"http://proxy.example:8080", "http", "proxy.example:8080"},
		{"127.0.0.1:7890", "http", "127.0.0.1:7890"},
	}
	for _, c := range cases {
		u, err := parseProxyURL(c.raw)
		if err != nil {
			t.Fatalf("parseProxyURL(%q): %v", c.raw, err)
		}
		if u.Scheme != c.scheme || u.Host != c.host {
			t.Fatalf("parseProxyURL(%q) = %s %s", c.raw, u.Scheme, u.Host)
		}
	}
}

func TestParseWindowsProxyServer(t *testing.T) {
	u, ok := parseWindowsProxyServer("http=127.0.0.1:8080;https=127.0.0.1:8443")
	if !ok || u.Scheme != "http" || u.Host != "127.0.0.1:8443" {
		t.Fatalf("https server = %+v %v", u, ok)
	}
	u, ok = parseWindowsProxyServer("socks=127.0.0.1:1080;http=127.0.0.1:8080")
	if !ok || u.Scheme != "socks5" || u.Host != "127.0.0.1:1080" {
		t.Fatalf("socks server = %+v %v", u, ok)
	}
}

func TestHTTPConnectDialer(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		br := bufio.NewReader(conn)
		line, _ := br.ReadString('\n')
		if !strings.HasPrefix(line, "CONNECT telegram.example:443 ") {
			return
		}
		for {
			line, err := br.ReadString('\n')
			if err != nil || strings.TrimSpace(line) == "" {
				break
			}
		}
		_, _ = io.WriteString(conn, "HTTP/1.1 200 Connection Established\r\n\r\n")
		buf := make([]byte, 4)
		if _, err := io.ReadFull(br, buf); err != nil {
			return
		}
		_, _ = conn.Write(buf)
	}()
	p := &Proxy{URL: mustURL(t, "http://"+ln.Addr().String())}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	conn, err := p.DialContext(ctx, "tcp", "telegram.example:443")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.Write([]byte("ping")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4)
	if _, err := io.ReadFull(conn, buf); err != nil {
		t.Fatal(err)
	}
	if string(buf) != "ping" {
		t.Fatalf("echo = %q", buf)
	}
	<-done
}

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := parseProxyURL(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestManualProxy(t *testing.T) {
	p, err := Manual("SOCKS5", "127.0.0.1", 0, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if p.URL.Scheme != "socks5" || p.URL.Host != "127.0.0.1:1080" || p.Source != "manual proxy" {
		t.Fatalf("socks = %+v", p.URL)
	}
	p, err = Manual("http", "proxy.example:8080", 0, "user", "secret")
	if err != nil {
		t.Fatal(err)
	}
	if p.URL.Scheme != "http" || p.URL.Host != "proxy.example:8080" || !strings.Contains(p.Display(), "user") {
		t.Fatalf("http = %+v", p.URL)
	}
	if strings.Contains(p.Display(), "secret") {
		t.Fatalf("display leaks password: %s", p.Display())
	}
	if _, err := Manual("socks5", " ", 1080, "", ""); err == nil {
		t.Fatal("empty host accepted")
	}
	if _, err := Manual("socks5", "http://127.0.0.1", 1080, "", ""); err == nil {
		t.Fatal("scheme in host accepted")
	}
	if _, err := Manual("socks5", "127.0.0.1", 70000, "", ""); err == nil {
		t.Fatal("invalid port accepted")
	}
}

func TestPACFindProxyForURL(t *testing.T) {
	script := `
function FindProxyForURL(url, host) {
  if (shExpMatch(host, "*.telegram.org")) return "SOCKS5 127.0.0.1:1080; DIRECT";
  if (dnsDomainIs(host, ".example.com")) return "PROXY proxy.local:8080; HTTPS secure.local:8443";
  if (isPlainHostName(host)) return "DIRECT";
  return "DIRECT";
}`
	p, err := newPACScript([]byte(script))
	if err != nil {
		t.Fatal(err)
	}
	got := p.proxiesFor("149.154.167.51:443")
	if len(got) != 1 || got[0] != nil {
		t.Fatalf("IP result = %+v", got)
	}
	got = p.proxiesFor("dc1.telegram.org:443")
	if len(got) != 2 || got[0] == nil || got[0].URL.Scheme != "socks5" || got[0].URL.Host != "127.0.0.1:1080" || got[1] != nil {
		t.Fatalf("telegram result = %+v", got)
	}
	got = p.proxiesFor("api.example.com:443")
	if len(got) != 2 || got[0] == nil || got[0].URL.Scheme != "http" || got[0].URL.Host != "proxy.local:8080" ||
		got[1] == nil || got[1].URL.Scheme != "https" || got[1].URL.Host != "secure.local:8443" {
		t.Fatalf("example result = %+v", got)
	}
}

func TestPACDefaultsAndDirect(t *testing.T) {
	if got := parsePACResult("PROXY proxy.local; DIRECT"); len(got) != 2 || got[0].URL.Host != "proxy.local:80" {
		t.Fatalf("proxy defaults = %+v", got)
	}
	if got := parsePACResult("SOCKS proxy.local"); len(got) != 1 || got[0].URL.Host != "proxy.local:1080" {
		t.Fatalf("socks defaults = %+v", got)
	}
	if _, err := newPACScript([]byte(`function FindProxyForURL(){}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := newPACScript([]byte(`var x = 1;`)); err == nil {
		t.Fatal("script without FindProxyForURL accepted")
	}
}

func TestPACLoadsLocalFile(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/proxy.pac"
	script := `function FindProxyForURL(url, host) { return "PROXY proxy.local:3128"; }`
	if err := os.WriteFile(path, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := PAC(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if p.URL != nil || !strings.Contains(p.Display(), "proxy.pac") {
		t.Fatalf("PAC proxy = %+v display=%q", p, p.Display())
	}
}

func TestParseProxyLinks(t *testing.T) {
	socks, err := ParseProxyLink("https://t.me/socks?server=proxy.example&port=1081&user=u&pass=p")
	if err != nil {
		t.Fatal(err)
	}
	if socks.Kind != "socks" || socks.Scheme != "socks5" || socks.Host != "proxy.example" || socks.Port != 1081 || socks.Username != "u" || socks.Password != "p" {
		t.Fatalf("socks link = %+v", socks)
	}
	mt, err := ParseProxyLink("tg://proxy?server=mtproxy.example&port=443&secret=dd0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	if mt.Kind != "mtproxy" || mt.Host != "mtproxy.example" || mt.Port != 443 || mt.Secret == "" {
		t.Fatalf("MTProto link = %+v", mt)
	}
	if _, err := ParseProxyLink("https://example.com/proxy?server=x&port=1&secret=y"); err == nil {
		t.Fatal("unsupported host accepted")
	}
}

func TestDecodeProxyQR(t *testing.T) {
	const link = "https://t.me/socks?server=proxy.example&port=1080&user=u&pass=p"
	code, err := qr.Encode(link, qr.M)
	if err != nil {
		t.Fatal(err)
	}
	const scale, margin = 8, 32
	size := code.Size*scale + margin*2
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	for y := 0; y < code.Size; y++ {
		for x := 0; x < code.Size; x++ {
			if code.Black(x, y) {
				draw.Draw(img,
					image.Rect(margin+x*scale, margin+y*scale, margin+(x+1)*scale, margin+(y+1)*scale),
					image.NewUniform(color.Black), image.Point{}, draw.Src)
			}
		}
	}
	got, err := DecodeProxyQR(img)
	if err != nil {
		t.Fatal(err)
	}
	if got != link {
		t.Fatalf("decoded QR = %q", got)
	}
}
