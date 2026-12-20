package system

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func detectPlatform(ctx context.Context) (*Proxy, error) {
	runCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	out, err := exec.CommandContext(runCtx, "scutil", "--proxy").Output()
	cancel()
	if err != nil {
		return nil, nil
	}
	values := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		values[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	if values["ProxyAutoConfigEnable"] == "1" {
		if source := strings.TrimSpace(values["ProxyAutoConfigURLString"]); source != "" {
			if proxy, err := PAC(ctx, source); err == nil {
				return proxy, nil
			}
		}
	}
	if values["SOCKSEnable"] == "1" {
		if host := values["SOCKSProxy"]; host != "" {
			if port, _ := strconv.Atoi(values["SOCKSPort"]); port > 0 {
				return &Proxy{URL: proxyURL("socks5", host, port), Source: "macOS system proxy"}, nil
			}
		}
	}
	if values["HTTPSEnable"] == "1" {
		if host := values["HTTPSProxy"]; host != "" {
			if port, _ := strconv.Atoi(values["HTTPSPort"]); port > 0 {
				return &Proxy{URL: proxyURL("http", host, port), Source: "macOS system proxy"}, nil
			}
		}
	}
	if values["HTTPEnable"] == "1" {
		if host := values["HTTPProxy"]; host != "" {
			if port, _ := strconv.Atoi(values["HTTPPort"]); port > 0 {
				return &Proxy{URL: proxyURL("http", host, port), Source: "macOS system proxy"}, nil
			}
		}
	}
	return nil, nil
}
