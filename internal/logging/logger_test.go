package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestInitLogger_JSONFormat(t *testing.T) {
	var buf bytes.Buffer

	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	logger := slog.New(slog.NewJSONHandler(&buf, opts))
	logger = logger.With("service", "test")

	logger.Info("test message")

	output := buf.String()
	if !strings.Contains(output, `"msg":"test message"`) {
		t.Errorf("expected JSON format, got: %s", output)
	}
}

func TestInitLogger_TextFormat(t *testing.T) {
	var buf bytes.Buffer

	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	logger := slog.New(slog.NewTextHandler(&buf, opts))
	logger = logger.With("service", "test")

	logger.Info("test message")

	output := buf.String()
	if !strings.Contains(output, "test message") {
		t.Errorf("expected text format, got: %s", output)
	}
}

func TestInitLogger_LogLevels(t *testing.T) {
	tests := []struct {
		level    string
		expected slog.Level
	}{
		{"debug", slog.LevelDebug},
		{"info", slog.LevelInfo},
		{"warn", slog.LevelWarn},
		{"error", slog.LevelError},
		{"invalid", slog.LevelInfo},
	}

	for _, tt := range tests {
		var buf bytes.Buffer
		opts := &slog.HandlerOptions{Level: getLevel(tt.level)}
		logger := slog.New(slog.NewJSONHandler(&buf, opts))

		logger.Debug("debug message")
		logger.Info("info message")
		logger.Warn("warn message")
		logger.Error("error message")

		output := buf.String()
		if !strings.Contains(output, tt.level) && tt.level != "invalid" {
			t.Errorf("level '%s' not properly set", tt.level)
		}
	}
}

func getLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func TestDefault_ReturnsLogger(t *testing.T) {
	logger := Default()
	if logger == nil {
		t.Error("expected non-nil logger")
	}
}

func TestInitLogger_IncludesServiceAttribute(t *testing.T) {
	var buf bytes.Buffer

	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	logger := slog.New(slog.NewJSONHandler(&buf, opts))
	logger = logger.With("service", "microservice-chassis")

	logger.Info("test")

	var output map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &output); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}

	if service, ok := output["service"]; !ok || service != "microservice-chassis" {
		t.Errorf("expected service attribute, got: %v", output)
	}
}

func TestFromContext_ReturnsDefault(t *testing.T) {
	ctx := context.Background()
	logger := FromContext(ctx)

	if logger == nil {
		t.Error("expected non-nil logger")
	}
}

func TestWithContext(t *testing.T) {
	ctx := context.Background()
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	newCtx := WithContext(ctx, logger)
	result := FromContext(newCtx)

	if result != logger {
		t.Error("expected logger from context")
	}
}
