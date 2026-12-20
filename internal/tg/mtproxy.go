package tg

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/gotd/td/mtproxy"
)

type MTProxy struct {
	Addr   string
	Secret []byte
}

func (m *MTProxy) Display() string {
	if m == nil {
		return ""
	}
	return "MTProto · " + m.Addr
}

func ParseMTProxy(host string, port int, secret string) (*MTProxy, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		return nil, fmt.Errorf("MTProto proxy host is empty")
	}
	if strings.Contains(host, "://") {
		return nil, fmt.Errorf("MTProto proxy host must not contain a scheme")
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
		return nil, fmt.Errorf("invalid MTProto proxy host %q", host)
	}
	if port == 0 {
		port = 443
	}
	if port < 1 || port > 65535 {
		return nil, fmt.Errorf("invalid MTProto proxy port %d", port)
	}
	raw, err := decodeMTSecret(secret)
	if err != nil {
		return nil, err
	}
	return &MTProxy{
		Addr:   net.JoinHostPort(host, strconv.Itoa(port)),
		Secret: raw,
	}, nil
}

func decodeMTSecret(secret string) ([]byte, error) {
	secret = strings.TrimSpace(secret)
	secret = strings.ReplaceAll(secret, " ", "")
	if secret == "" {
		return nil, fmt.Errorf("MTProto proxy secret is empty")
	}
	var candidates [][]byte
	if raw, err := hex.DecodeString(secret); err == nil {
		candidates = append(candidates, raw)
	}
	normalized := strings.ReplaceAll(strings.ReplaceAll(secret, "-", "+"), "_", "/")
	for _, encoding := range []*base64.Encoding{
		base64.StdEncoding, base64.RawStdEncoding,
	} {
		if raw, err := encoding.DecodeString(normalized); err == nil {
			candidates = append(candidates, raw)
		}
	}
	for _, raw := range candidates {
		if _, err := mtproxy.ParseSecret(raw); err == nil {
			return raw, nil
		}
	}
	return nil, fmt.Errorf("invalid MTProto proxy secret")
}
