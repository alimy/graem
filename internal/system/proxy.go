package system

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	xproxy "golang.org/x/net/proxy"
)

type Proxy struct {
	URL     *url.URL
	NoProxy string
	Source  string
	pac     *pacScript
}

func Detect(ctx context.Context) (*Proxy, error) {
	if p := fromEnvironment(os.Getenv); p != nil {
		return p, nil
	}
	return detectPlatform(ctx)
}

func fromEnvironment(lookup func(string) string) *Proxy {
	noProxy := first(lookup, "NO_PROXY", "no_proxy")
	for _, key := range []string{"ALL_PROXY", "all_proxy", "HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy"} {
		raw := strings.TrimSpace(lookup(key))
		if raw == "" {
			continue
		}
		u, err := parseProxyURL(raw)
		if err != nil {
			continue
		}
		return &Proxy{URL: u, NoProxy: noProxy, Source: "environment (" + key + ")"}
	}
	return nil
}

func Manual(scheme, host string, port int, username, password string) (*Proxy, error) {
	scheme = strings.ToLower(strings.TrimSpace(scheme))
	switch scheme {
	case "socks", "socks5", "socks5h":
		scheme = "socks5"
	case "http", "https":
	default:
		return nil, fmt.Errorf("unsupported proxy scheme %q", scheme)
	}
	host = strings.TrimSpace(host)
	if host == "" {
		return nil, fmt.Errorf("proxy host is empty")
	}
	if strings.Contains(host, "://") {
		return nil, fmt.Errorf("proxy host must not contain a scheme")
	}
	if h, p, err := net.SplitHostPort(host); err == nil {
		host = h
		if port == 0 {
			if parsed, err := strconv.Atoi(p); err == nil {
				port = parsed
			}
		}
	}
	host = strings.Trim(host, "[]")
	if strings.ContainsAny(host, " \t\r\n/@") {
		return nil, fmt.Errorf("invalid proxy host %q", host)
	}
	if port == 0 {
		switch scheme {
		case "socks5":
			port = 1080
		default:
			port = 80
		}
	}
	if port < 1 || port > 65535 {
		return nil, fmt.Errorf("invalid proxy port %d", port)
	}
	u := &url.URL{Scheme: scheme, Host: net.JoinHostPort(host, strconv.Itoa(port))}
	if username != "" {
		if password != "" {
			u.User = url.UserPassword(username, password)
		} else {
			u.User = url.User(username)
		}
	}
	return &Proxy{URL: u, NoProxy: first(os.Getenv, "NO_PROXY", "no_proxy"), Source: "manual proxy"}, nil
}

func parseProxyURL(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("empty proxy")
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	switch strings.ToLower(u.Scheme) {
	case "socks", "socks5", "socks5h":
		u.Scheme = "socks5"
	case "http", "https":
	default:
		return nil, fmt.Errorf("unsupported proxy scheme %q", u.Scheme)
	}
	if u.Host == "" {
		return nil, fmt.Errorf("proxy has no host")
	}
	if u.Port() == "" {
		port := "80"
		switch u.Scheme {
		case "socks5":
			port = "1080"
		case "https":
			port = "443"
		}
		u.Host = net.JoinHostPort(u.Hostname(), port)
	}
	return u, nil
}

func first(lookup func(string) string, keys ...string) string {
	for _, key := range keys {
		if v := strings.TrimSpace(lookup(key)); v != "" {
			return v
		}
	}
	return ""
}

func (p *Proxy) Address() string {
	if p == nil || p.URL == nil {
		return ""
	}
	return p.URL.Host
}

func (p *Proxy) Display() string {
	if p == nil {
		return ""
	}
	if p.pac != nil {
		return p.Source
	}
	if p.URL == nil {
		return ""
	}
	u := *p.URL
	if u.User != nil {
		u.User = url.User(u.User.Username())
	}
	return u.String()
}

func (p *Proxy) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	if p == nil {
		return directDial(ctx, network, addr)
	}
	if p.pac != nil {
		return p.dialPAC(ctx, network, addr)
	}
	if p.URL == nil {
		return directDial(ctx, network, addr)
	}
	return p.dialFixed(ctx, network, addr)
}

func (p *Proxy) dialPAC(ctx context.Context, network, addr string) (net.Conn, error) {
	candidates := p.pac.proxiesFor(addr)
	if len(candidates) == 0 {
		return directDial(ctx, network, addr)
	}
	var lastErr error
	for _, candidate := range candidates {
		var (
			conn net.Conn
			err  error
		)
		if candidate == nil {
			conn, err = directDial(ctx, network, addr)
		} else {
			conn, err = candidate.dialFixed(ctx, network, addr)
		}
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = errors.New("PAC returned no usable proxy")
	}
	return nil, lastErr
}

func (p *Proxy) dialFixed(ctx context.Context, network, addr string) (net.Conn, error) {
	if p.bypass(addr) {
		return directDial(ctx, network, addr)
	}
	switch strings.ToLower(p.URL.Scheme) {
	case "socks5":
		var auth *xproxy.Auth
		if p.URL.User != nil {
			auth = &xproxy.Auth{User: p.URL.User.Username()}
			auth.Password, _ = p.URL.User.Password()
		}
		forward := &net.Dialer{Timeout: 20 * time.Second, KeepAlive: 30 * time.Second}
		d, err := xproxy.SOCKS5("tcp", p.URL.Host, auth, forward)
		if err != nil {
			return nil, err
		}
		if cd, ok := d.(xproxy.ContextDialer); ok {
			return cd.DialContext(ctx, network, addr)
		}
		return d.Dial(network, addr)
	case "http", "https":
		return p.dialHTTPConnect(ctx, addr)
	default:
		return directDial(ctx, network, addr)
	}
}

func directDial(ctx context.Context, network, addr string) (net.Conn, error) {
	d := &net.Dialer{Timeout: 20 * time.Second, KeepAlive: 30 * time.Second}
	return d.DialContext(ctx, network, addr)
}

func (p *Proxy) dialHTTPConnect(ctx context.Context, addr string) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: 20 * time.Second, KeepAlive: 30 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", p.URL.Host)
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	if strings.EqualFold(p.URL.Scheme, "https") {
		tlsConn := tls.Client(conn, &tls.Config{
			ServerName: p.URL.Hostname(),
			MinVersion: tls.VersionTLS12,
		})
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			_ = conn.Close()
			return nil, err
		}
		conn = tlsConn
	}

	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	var req strings.Builder
	fmt.Fprintf(&req, "CONNECT %s HTTP/1.1\r\nHost: %s\r\nProxy-Connection: Keep-Alive\r\n", addr, addr)
	if p.URL.User != nil {
		user := p.URL.User.Username()
		pass, _ := p.URL.User.Password()
		token := base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
		fmt.Fprintf(&req, "Proxy-Authorization: Basic %s\r\n", token)
	}
	req.WriteString("\r\n")
	if _, err := io.WriteString(conn, req.String()); err != nil {
		_ = conn.Close()
		return nil, err
	}
	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodConnect})
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = conn.Close()
		return nil, fmt.Errorf("proxy CONNECT failed: %s", resp.Status)
	}
	_ = conn.SetDeadline(time.Time{})
	if br.Buffered() > 0 {
		return &bufferedConn{Conn: conn, r: br}, nil
	}
	return conn, nil
}

type bufferedConn struct {
	net.Conn
	r *bufio.Reader
}

func (c *bufferedConn) Read(b []byte) (int, error) { return c.r.Read(b) }

func (p *Proxy) bypass(addr string) bool {
	if p == nil || strings.TrimSpace(p.NoProxy) == "" {
		return false
	}
	host := addr
	if h, _, err := net.SplitHostPort(addr); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	host = strings.ToLower(host)
	ip := net.ParseIP(host)
	for _, raw := range strings.FieldsFunc(p.NoProxy, func(r rune) bool { return r == ',' || r == ';' || r == ' ' }) {
		pattern := strings.ToLower(strings.TrimSpace(raw))
		if pattern == "" {
			continue
		}
		if pattern == "*" {
			return true
		}
		if pattern == "<local>" {
			if host == "localhost" || strings.HasSuffix(host, ".localhost") || ip != nil && ip.IsLoopback() {
				return true
			}
			continue
		}
		if strings.Contains(pattern, "/") && ip != nil {
			if _, network, err := net.ParseCIDR(pattern); err == nil && network.Contains(ip) {
				return true
			}
			continue
		}
		if h, _, err := net.SplitHostPort(pattern); err == nil {
			pattern = h
		}
		pattern = strings.TrimPrefix(pattern, ".")
		if host == pattern || strings.HasSuffix(host, "."+pattern) {
			return true
		}
	}
	return false
}

func parseWindowsProxyServer(raw string) (*url.URL, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, false
	}
	if strings.Contains(raw, "=") {
		var httpProxy, httpsProxy, socksProxy string
		for _, part := range strings.Split(raw, ";") {
			key, value, ok := strings.Cut(strings.TrimSpace(part), "=")
			if !ok {
				continue
			}
			switch strings.ToLower(strings.TrimSpace(key)) {
			case "http":
				httpProxy = strings.TrimSpace(value)
			case "https":
				httpsProxy = strings.TrimSpace(value)
			case "socks", "socks5":
				socksProxy = strings.TrimSpace(value)
			}
		}
		for _, value := range []struct {
			scheme string
			raw    string
		}{
			{"socks5", socksProxy},
			{"http", httpsProxy},
			{"http", httpProxy},
		} {
			if value.raw == "" {
				continue
			}
			if u, err := parseProxyURL(value.scheme + "://" + value.raw); err == nil {
				return u, true
			}
		}
		return nil, false
	}
	u, err := parseProxyURL(raw)
	return u, err == nil
}

func proxyURL(scheme, host string, port int) *url.URL {
	return &url.URL{
		Scheme: scheme,
		Host:   net.JoinHostPort(strings.Trim(host, "[]"), fmt.Sprint(port)),
	}
}
