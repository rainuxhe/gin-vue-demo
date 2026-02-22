package logger

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"gin-vue-demo/internal/config"
	"gopkg.in/natefinch/lumberjack.v2"
)

func New(cfg config.LogConfig) *slog.Logger {
	var level slog.Level
	switch cfg.Level {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: level}

	var writer io.Writer
	switch cfg.Output {
	case "file":
		writer = createFileWriter(cfg)
	case "both":
		fileWriter := createFileWriter(cfg)
		writer = io.MultiWriter(os.Stdout, fileWriter)
	default:
		writer = os.Stdout
	}

	handler := slog.NewJSONHandler(writer, opts)
	logger := slog.New(handler)
	slog.SetDefault(logger)

	return logger
}

func createFileWriter(cfg config.LogConfig) io.Writer {
	dir := filepath.Dir(cfg.FilePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		panic(err)
	}

	return &lumberjack.Logger{
		Filename:   cfg.FilePath,
		MaxSize:    cfg.MaxSize,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,
		Compress:   true,
	}
}
