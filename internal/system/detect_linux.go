package system

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func detectPlatform(ctx context.Context) (*Proxy, error) {
	if _, err := exec.LookPath("gsettings"); err != nil {
		return nil, nil
	}
	mode, err := gsettingsGet(ctx, "org.gnome.system.proxy", "mode")
	if err != nil {
		return nil, nil
	}
	if mode == "auto" {
		source, _ := gsettingsGet(ctx, "org.gnome.system.proxy", "autoconfig-url")
		if strings.TrimSpace(source) != "" {
			return PAC(ctx, source)
		}
		return nil, nil
	}
	if mode != "manual" {
		return nil, nil
	}
	if host, port := gsettingsProxy(ctx, "org.gnome.system.proxy.socks"); host != "" && port > 0 {
		return &Proxy{
			URL:    proxyURL("socks5", host, port),
			Source: "GNOME system proxy",
		}, nil
	}
	if host, port := gsettingsProxy(ctx, "org.gnome.system.proxy.https"); host != "" && port > 0 {
		return &Proxy{
			URL:    proxyURL("http", host, port),
			Source: "GNOME system proxy",
		}, nil
	}
	if host, port := gsettingsProxy(ctx, "org.gnome.system.proxy.http"); host != "" && port > 0 {
		return &Proxy{
			URL:    proxyURL("http", host, port),
			Source: "GNOME system proxy",
		}, nil
	}
	return nil, nil
}

func gsettingsProxy(ctx context.Context, schema string) (string, int) {
	host, _ := gsettingsGet(ctx, schema, "host")
	portString, _ := gsettingsGet(ctx, schema, "port")
	port, _ := strconv.Atoi(portString)
	return host, port
}

func gsettingsGet(ctx context.Context, schema, key string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "gsettings", "get", schema, key).Output()
	if err != nil {
		return "", err
	}
	value := strings.TrimSpace(string(out))
	value = strings.Trim(value, "'\"")
	return value, nil
}
