package app

import "go.uber.org/zap"

func zapString(key, value string) zap.Field    { return zap.String(key, value) }
func zapBool(key string, value bool) zap.Field { return zap.Bool(key, value) }
func zapErr(err error) zap.Field               { return zap.Error(err) }
