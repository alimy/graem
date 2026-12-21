package system

import (
	"fmt"
	"image"
	"net/url"
	"strconv"
	"strings"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

type ProxyLink struct {
	Kind     string
	Scheme   string
	Host     string
	Port     int
	Username string
	Password string
	Secret   string
}

func ParseProxyLink(raw string) (ProxyLink, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ProxyLink{}, fmt.Errorf("proxy link is empty")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ProxyLink{}, err
	}
	kind := ""
	switch strings.ToLower(u.Scheme) {
	case "tg":
		kind = strings.ToLower(strings.Trim(u.Host, "/"))
	case "http", "https":
		host := strings.ToLower(u.Hostname())
		if host != "t.me" && host != "telegram.me" {
			return ProxyLink{}, fmt.Errorf("unsupported proxy link host %q", host)
		}
		kind = strings.ToLower(strings.Trim(u.Path, "/"))
	default:
		return ProxyLink{}, fmt.Errorf("unsupported proxy link scheme %q", u.Scheme)
	}
	query := map[string]string{}
	for key, values := range u.Query() {
		if len(values) > 0 {
			query[strings.ToLower(key)] = values[0]
		}
	}
	host := strings.TrimSpace(query["server"])
	if host == "" {
		return ProxyLink{}, fmt.Errorf("proxy link has no server")
	}
	port, _ := strconv.Atoi(strings.TrimSpace(query["port"]))
	if port == 0 {
		switch kind {
		case "proxy":
			port = 443
		case "socks":
			port = 1080
		default:
			port = 80
		}
	}
	if port < 1 || port > 65535 {
		return ProxyLink{}, fmt.Errorf("invalid proxy port %d", port)
	}
	switch kind {
	case "socks":
		return ProxyLink{
			Kind: "socks", Scheme: "socks5", Host: host, Port: port,
			Username: query["user"], Password: query["pass"],
		}, nil
	case "proxy":
		secret := strings.TrimSpace(query["secret"])
		if secret == "" {
			return ProxyLink{}, fmt.Errorf("MTProto proxy link has no secret")
		}
		return ProxyLink{Kind: "mtproxy", Host: host, Port: port, Secret: secret}, nil
	default:
		return ProxyLink{}, fmt.Errorf("unsupported proxy link %q", kind)
	}
}

func DecodeProxyQR(img image.Image) (string, error) {
	if img == nil {
		return "", fmt.Errorf("QR image is empty")
	}
	bitmap, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return "", err
	}
	result, err := qrcode.NewQRCodeReader().Decode(bitmap, nil)
	if err != nil {
		return "", err
	}
	payload := strings.TrimSpace(result.GetText())
	if _, err := ParseProxyLink(payload); err != nil {
		return "", err
	}
	return payload, nil
}
