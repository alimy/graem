package system

import (
	"context"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func detectPlatform(ctx context.Context) (*Proxy, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Internet Settings`,
		registry.QUERY_VALUE)
	if err != nil {
		return nil, nil
	}
	defer key.Close()

	if source, _, err := key.GetStringValue("AutoConfigURL"); err == nil && strings.TrimSpace(source) != "" {
		if proxy, err := PAC(ctx, source); err == nil {
			return proxy, nil
		}
	}
	enabled, _, err := key.GetIntegerValue("ProxyEnable")
	if err != nil || enabled == 0 {
		return nil, nil
	}
	server, _, err := key.GetStringValue("ProxyServer")
	if err != nil {
		return nil, nil
	}
	u, ok := parseWindowsProxyServer(server)
	if !ok {
		return nil, nil
	}
	override, _, _ := key.GetStringValue("ProxyOverride")
	return &Proxy{URL: u, NoProxy: override, Source: "Windows system proxy"}, nil
}
