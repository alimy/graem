package system

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dop251/goja"
)

type pacScript struct {
	mu   sync.Mutex
	vm   *goja.Runtime
	find goja.Callable
}

func ValidatePACSource(source string) error {
	_, err := normalizePACSource(source)
	return err
}

func PAC(ctx context.Context, source string) (*Proxy, error) {
	source, err := normalizePACSource(source)
	if err != nil {
		return nil, err
	}
	data, err := readPAC(ctx, source)
	if err != nil {
		return nil, err
	}
	script, err := newPACScript(data)
	if err != nil {
		return nil, err
	}
	return &Proxy{Source: "PAC (" + source + ")", pac: script}, nil
}

func normalizePACSource(source string) (string, error) {
	source = strings.TrimSpace(source)
	if source == "" {
		return "", errors.New("PAC address is empty")
	}
	if strings.Contains(source, "://") {
		u, err := url.Parse(source)
		if err != nil {
			return "", err
		}
		switch strings.ToLower(u.Scheme) {
		case "http", "https":
			if u.Host == "" {
				return "", errors.New("PAC address has no host")
			}
			return u.String(), nil
		case "file":
			if u.Path == "" {
				return "", errors.New("PAC file path is empty")
			}
			return u.String(), nil
		default:
			return "", fmt.Errorf("unsupported PAC scheme %q", u.Scheme)
		}
	}
	return source, nil
}

func readPAC(ctx context.Context, source string) ([]byte, error) {
	if strings.HasPrefix(strings.ToLower(source), "http://") || strings.HasPrefix(strings.ToLower(source), "https://") {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
		if err != nil {
			return nil, err
		}
		client := &http.Client{Timeout: 20 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, fmt.Errorf("PAC request failed: %s", resp.Status)
		}
		return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	}
	if strings.HasPrefix(strings.ToLower(source), "file://") {
		u, err := url.Parse(source)
		if err != nil {
			return nil, err
		}
		source = u.Path
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return nil, err
	}
	if len(data) > 1<<20 {
		return nil, errors.New("PAC script is too large")
	}
	return data, nil
}

func newPACScript(data []byte) (*pacScript, error) {
	vm := goja.New()
	p := &pacScript{vm: vm}
	vm.Set("alert", func(string) {})
	vm.Set("isPlainHostName", func(host string) bool { return !strings.Contains(host, ".") })
	vm.Set("dnsDomainIs", func(host, domain string) bool {
		return strings.HasSuffix(strings.ToLower(host), strings.ToLower(domain))
	})
	vm.Set("localHostOrDomainIs", func(host, hostdom string) bool {
		host, hostdom = strings.ToLower(host), strings.ToLower(hostdom)
		return host == hostdom || strings.HasPrefix(hostdom, host+".")
	})
	vm.Set("dnsDomainLevels", func(host string) int { return strings.Count(host, ".") })
	vm.Set("shExpMatch", func(str, pattern string) bool {
		return shellMatch(strings.ToLower(str), strings.ToLower(pattern))
	})
	vm.Set("dnsResolve", func(host string) string {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		ips, err := net.DefaultResolver.LookupHost(ctx, host)
		if err != nil || len(ips) == 0 {
			return ""
		}
		return ips[0]
	})
	vm.Set("isResolvable", func(host string) bool {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		ips, err := net.DefaultResolver.LookupHost(ctx, host)
		return err == nil && len(ips) > 0
	})
	vm.Set("isInNet", func(host, pattern, mask string) bool {
		ip := net.ParseIP(host)
		if ip == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil || len(ips) == 0 {
				return false
			}
			ip = ips[0].IP
		}
		ip = ip.To4()
		network := net.ParseIP(pattern).To4()
		maskIP := net.ParseIP(mask).To4()
		if ip == nil || network == nil || maskIP == nil {
			return false
		}
		for i := 0; i < 4; i++ {
			if ip[i]&maskIP[i] != network[i]&maskIP[i] {
				return false
			}
		}
		return true
	})
	vm.Set("weekdayRange", func(call goja.FunctionCall) goja.Value {
		args, gmt := pacArgs(call)
		now := time.Now()
		if gmt {
			now = now.UTC()
		}
		day := strings.ToUpper(now.Format("Mon"))
		index := pacWeekday(day)
		if len(args) == 0 {
			return vm.ToValue(false)
		}
		start := pacWeekday(strings.ToUpper(args[0]))
		end := start
		if len(args) > 1 {
			end = pacWeekday(strings.ToUpper(args[1]))
		}
		if index < 0 || start < 0 || end < 0 {
			return vm.ToValue(false)
		}
		if start <= end {
			return vm.ToValue(index >= start && index <= end)
		}
		return vm.ToValue(index >= start || index <= end)
	})
	vm.Set("timeRange", func(call goja.FunctionCall) goja.Value {
		args, gmt := pacArgs(call)
		now := time.Now()
		if gmt {
			now = now.UTC()
		}
		values := pacInts(args)
		if len(values) == 0 {
			return vm.ToValue(false)
		}
		current := now.Hour()*3600 + now.Minute()*60 + now.Second()
		start := values[0] * 3600
		if len(values) > 1 {
			start += values[1] * 60
		}
		if len(values) > 2 {
			start += values[2]
		}
		end := start + 3599
		switch {
		case len(values) >= 6:
			end = values[3]*3600 + values[4]*60 + values[5] + 59
		case len(values) == 5:
			end = values[3]*3600 + values[4]*60 + 59
		case len(values) == 4:
			end = values[3]*3600 + 3599
		case len(values) == 3:
			end = values[0]*3600 + 86399
		case len(values) == 2:
			end = values[1]*3600 + 3599
		}
		if start <= end {
			return vm.ToValue(current >= start && current <= end)
		}
		return vm.ToValue(current >= start || current <= end)
	})
	vm.Set("dateRange", func(call goja.FunctionCall) goja.Value {
		args, gmt := pacArgs(call)
		now := time.Now()
		if gmt {
			now = now.UTC()
		}
		if len(args) == 0 {
			return vm.ToValue(false)
		}
		start, ok := pacDate(args)
		if !ok {
			return vm.ToValue(false)
		}
		end := start
		if len(args) >= 4 {
			if parsed, ok := pacDate(args[3:]); ok {
				end = parsed
			}
		}
		current := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		if !end.After(start) {
			end = start
		}
		return vm.ToValue(!current.Before(start) && !current.After(end))
	})
	vm.Set("myIpAddress", func() string {
		conn, err := net.Dial("udp", "8.8.8.8:80")
		if err != nil {
			return "127.0.0.1"
		}
		defer conn.Close()
		if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok && addr.IP != nil {
			return addr.IP.String()
		}
		return "127.0.0.1"
	})
	if _, err := vm.RunString(string(data)); err != nil {
		return nil, fmt.Errorf("invalid PAC script: %w", err)
	}
	fn, ok := goja.AssertFunction(vm.Get("FindProxyForURL"))
	if !ok {
		return nil, errors.New("PAC script has no FindProxyForURL")
	}
	p.find = fn
	return p, nil
}

func (p *pacScript) proxiesFor(addr string) []*Proxy {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	rawURL := "https://" + host + "/"
	p.mu.Lock()
	defer p.mu.Unlock()
	value, err := p.find(goja.Undefined(), p.vm.ToValue(rawURL), p.vm.ToValue(host))
	if err != nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return nil
	}
	return parsePACResult(value.String())
}

func parsePACResult(result string) []*Proxy {
	parts := strings.Split(result, ";")
	proxies := make([]*Proxy, 0, len(parts))
	for _, part := range parts {
		fields := strings.Fields(part)
		if len(fields) == 0 {
			continue
		}
		kind := strings.ToUpper(fields[0])
		if kind == "DIRECT" {
			proxies = append(proxies, nil)
			continue
		}
		if len(fields) < 2 {
			continue
		}
		scheme := ""
		switch kind {
		case "PROXY", "HTTP":
			scheme = "http"
		case "HTTPS":
			scheme = "https"
		case "SOCKS", "SOCKS5":
			scheme = "socks5"
		default:
			continue
		}
		host := fields[1]
		if _, _, err := net.SplitHostPort(host); err != nil {
			port := "80"
			if scheme == "https" {
				port = "443"
			} else if scheme == "socks5" {
				port = "1080"
			}
			host = net.JoinHostPort(host, port)
		}
		u := &url.URL{Scheme: scheme, Host: host}
		proxies = append(proxies, &Proxy{URL: u, Source: "PAC"})
	}
	return proxies
}

func pacArgs(call goja.FunctionCall) ([]string, bool) {
	args := make([]string, 0, len(call.Arguments))
	gmt := false
	for _, argument := range call.Arguments {
		value := strings.TrimSpace(argument.String())
		if strings.EqualFold(value, "GMT") {
			gmt = true
			continue
		}
		args = append(args, value)
	}
	return args, gmt
}

func pacWeekday(value string) int {
	switch value {
	case "SUN":
		return 0
	case "MON":
		return 1
	case "TUE":
		return 2
	case "WED":
		return 3
	case "THU":
		return 4
	case "FRI":
		return 5
	case "SAT":
		return 6
	default:
		return -1
	}
}

func pacInts(args []string) []int {
	out := make([]int, 0, len(args))
	for _, arg := range args {
		value, err := strconv.Atoi(arg)
		if err != nil {
			return nil
		}
		out = append(out, value)
	}
	return out
}

func pacDate(args []string) (time.Time, bool) {
	if len(args) == 0 {
		return time.Time{}, false
	}
	now := time.Now()
	day := now.Day()
	month := now.Month()
	year := now.Year()
	if value, err := strconv.Atoi(args[0]); err == nil {
		day = value
	} else {
		return time.Time{}, false
	}
	if len(args) > 1 {
		if value, err := strconv.Atoi(args[1]); err == nil {
			month = time.Month(value)
		} else if parsed, ok := pacMonth(args[1]); ok {
			month = parsed
		} else {
			return time.Time{}, false
		}
	}
	if len(args) > 2 {
		if value, err := strconv.Atoi(args[2]); err == nil {
			year = value
		} else {
			return time.Time{}, false
		}
	}
	return time.Date(year, month, day, 0, 0, 0, 0, now.Location()), true
}

func pacMonth(value string) (time.Month, bool) {
	months := map[string]time.Month{
		"JAN": time.January, "FEB": time.February, "MAR": time.March,
		"APR": time.April, "MAY": time.May, "JUN": time.June,
		"JUL": time.July, "AUG": time.August, "SEP": time.September,
		"OCT": time.October, "NOV": time.November, "DEC": time.December,
	}
	month, ok := months[strings.ToUpper(value)]
	return month, ok
}

func shellMatch(str, pattern string) bool {
	ok, err := path.Match(pattern, str)
	return err == nil && ok
}
