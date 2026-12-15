package systemproxy

import (
	"context"

	"golang.org/x/sys/windows/registry"
)

func detectPlatform(context.Context) (*Proxy, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Internet Settings`,
		registry.QUERY_VALUE)
	if err != nil {
		return nil, nil
	}
	defer key.Close()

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
