package logging

import (
	"os"
	"strings"

	"github.com/gotd/log"
	"github.com/gotd/log/logzap"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"

	"github.com/alimy/graem/internal/config"
)

type Logger struct {
	Zap    *zap.Logger
	file   *lumberjack.Logger
	level  zap.AtomicLevel
	closed bool
}

func New(cfg *config.Config, paths config.Paths) (*Logger, error) {
	level := parseLevel(cfg.LogLevel)
	atomic := zap.NewAtomicLevelAt(level)

	file := &lumberjack.Logger{
		Filename:   paths.LogFile,
		MaxSize:    10,
		MaxBackups: 5,
		MaxAge:     14,
		Compress:   true,
	}

	fileEncoder := zapcore.NewJSONEncoder(zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	})
	consoleEncoder := zapcore.NewConsoleEncoder(zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalColorLevelEncoder,
		EncodeTime:     zapcore.TimeEncoderOfLayout("15:04:05"),
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	})

	fileCore := zapcore.NewCore(fileEncoder, zapcore.AddSync(file), atomic)
	consoleCore := zapcore.NewCore(consoleEncoder, zapcore.Lock(os.Stderr), atomic)
	core := zapcore.NewTee(fileCore, consoleCore)

	lg := zap.New(core,
		zap.AddCaller(),
		zap.AddStacktrace(zapcore.ErrorLevel),
		zap.Fields(
			zap.String("app", config.AppName),
			zap.String("version", config.Version),
		),
	)
	return &Logger{Zap: lg, file: file, level: atomic}, nil
}

func (l *Logger) Gotd(name string) log.Logger {
	z := l.Zap
	if name != "" {
		z = z.Named(name)
	}
	return logzap.New(z)
}

func (l *Logger) SetLevel(level string) {
	l.level.SetLevel(parseLevel(level))
}

func (l *Logger) Close() error {
	if l == nil || l.closed {
		return nil
	}
	l.closed = true
	_ = l.Zap.Sync()
	return l.file.Close()
}

func parseLevel(s string) zapcore.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return zapcore.DebugLevel
	case "warn", "warning":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	default:
		return zapcore.InfoLevel
	}
}

func MaskPhone(phone string) string {
	phone = strings.TrimSpace(phone)
	if len(phone) <= 4 {
		if phone == "" {
			return ""
		}
		return "***"
	}
	return strings.Repeat("*", len(phone)-4) + phone[len(phone)-4:]
}
