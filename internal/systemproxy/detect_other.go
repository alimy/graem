//go:build !linux && !darwin && !windows

package systemproxy

import "context"

func detectPlatform(context.Context) (*Proxy, error) { return nil, nil }
