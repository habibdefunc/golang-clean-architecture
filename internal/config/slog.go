package config

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/habibdefunc/golang-clean-architecture/internal/model"
	"github.com/spf13/viper"
)

// contextHandler wraps a slog.Handler to automatically inject contextual attributes such as request_id.
type contextHandler struct {
	slog.Handler
}

func (h *contextHandler) Handle(ctx context.Context, r slog.Record) error {
	if reqID := model.RequestIDFromContext(ctx); reqID != "" {
		r.AddAttrs(slog.String("request_id", reqID))
	}
	return h.Handler.Handle(ctx, r)
}

func (h *contextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &contextHandler{Handler: h.Handler.WithAttrs(attrs)}
}

func (h *contextHandler) WithGroup(name string) slog.Handler {
	return &contextHandler{Handler: h.Handler.WithGroup(name)}
}

// NewLogger creates a structured *slog.Logger configured from Viper.
// Supports LOG_LEVEL (debug/info/warn/error), LOG_FORMAT (json/text),
// LOG_OUTPUT (stdout/file/both), and LOG_FILE (e.g. logs/app.log).
// Returns the logger and a cleanup function to close any opened log file.
func NewLogger(v *viper.Viper) (*slog.Logger, func() error) {
	level := parseLogLevel(v.GetString("LOG_LEVEL"))
	format := strings.ToLower(strings.TrimSpace(v.GetString("LOG_FORMAT")))
	output := strings.ToLower(strings.TrimSpace(v.GetString("LOG_OUTPUT")))
	logFilePath := strings.TrimSpace(v.GetString("LOG_FILE"))

	writer, cleanup, fileErr := buildLogWriter(output, logFilePath)

	opts := &slog.HandlerOptions{
		Level:       level,
		ReplaceAttr: redactSensitiveAttr,
	}

	var baseHandler slog.Handler
	if format == "text" {
		baseHandler = slog.NewTextHandler(writer, opts)
	} else {
		baseHandler = slog.NewJSONHandler(writer, opts)
	}

	logger := slog.New(&contextHandler{Handler: baseHandler}).With(
		slog.String("app", v.GetString("APP_NAME")),
		slog.String("env", v.GetString("APP_ENV")),
	)
	slog.SetDefault(logger)

	if fileErr != nil {
		logger.Warn("failed to open log file, falling back to stdout",
			slog.String("log_file", logFilePath),
			slog.Any("error", fileErr),
		)
	}

	return logger, cleanup
}

func buildLogWriter(output, logFilePath string) (io.Writer, func() error, error) {
	noopClose := func() error { return nil }

	if output == "" {
		if logFilePath != "" {
			output = "both"
		} else {
			output = "stdout"
		}
	}

	if output == "stdout" {
		return os.Stdout, noopClose, nil
	}

	if logFilePath == "" {
		logFilePath = "logs/app.log"
	}

	file, err := openLogFile(logFilePath)
	if err != nil {
		return os.Stdout, noopClose, err
	}

	cleanup := func() error {
		return file.Close()
	}

	if output == "file" {
		return file, cleanup, nil
	}

	return io.MultiWriter(os.Stdout, file), cleanup, nil
}

func openLogFile(path string) (*os.File, error) {
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create log directory %q: %w", dir, err)
		}
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open log file %q: %w", path, err)
	}

	return file, nil
}

func redactSensitiveAttr(_ []string, a slog.Attr) slog.Attr {
	switch strings.ToLower(a.Key) {
	case "password", "pass", "secret", "token", "access_token", "refresh_token", "authorization", "api_key":
		return slog.String(a.Key, "[REDACTED]")
	default:
		return a
	}
}

func parseLogLevel(raw string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
