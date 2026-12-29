package i18n

import (
	"fmt"
	"os"
	"strings"
)

type Lang string

const (
	EN Lang = "en"
	ZH Lang = "zh"
)

var current = EN

func Resolve(requested string) Lang {
	switch strings.ToLower(strings.TrimSpace(requested)) {
	case "en":
		return EN
	case "zh", "zh-cn", "zh-hans", "zh-hans-cn":
		return ZH
	}
	loc := strings.ToLower(os.Getenv("LC_ALL"))
	if loc == "" {
		loc = strings.ToLower(os.Getenv("LANG"))
	}
	if strings.HasPrefix(loc, "zh") {
		return ZH
	}
	return EN
}

func SetLang(l Lang) {
	if l == ZH {
		current = ZH
		return
	}
	current = EN
}

func CurrentLang() Lang { return current }

func T(key string) string {
	if current == ZH {
		if v, ok := zh[key]; ok {
			return v
		}
	}
	if v, ok := en[key]; ok {
		return v
	}
	return key
}

func Tf(key string, args ...any) string {
	return fmt.Sprintf(T(key), args...)
}
