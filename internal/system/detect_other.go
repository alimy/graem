//go:build !linux && !darwin && !windows

package system

import "context"

func detectPlatform(context.Context) (*Proxy, error) { return nil, nil }
