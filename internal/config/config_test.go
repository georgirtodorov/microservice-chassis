package config

import (
	"os"
	"testing"
)

func TestLoad_Defaults(t *testing.T) {
	cfg := Load()

	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("expected host '0.0.0.0', got '%s'", cfg.Server.Host)
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("expected port 8080, got %d", cfg.Server.Port)
	}
	if cfg.Server.ReadTimeout != 30 {
		t.Errorf("expected read timeout 30, got %d", cfg.Server.ReadTimeout)
	}
	if cfg.Server.WriteTimeout != 30 {
		t.Errorf("expected write timeout 30, got %d", cfg.Server.WriteTimeout)
	}
	if cfg.Server.ShutdownTimeout != 30 {
		t.Errorf("expected shutdown timeout 30, got %d", cfg.Server.ShutdownTimeout)
	}
	if cfg.Log.Level != "debug" {
		t.Errorf("expected log level 'debug', got '%s'", cfg.Log.Level)
	}
	if cfg.Log.Format != "json" {
		t.Errorf("expected log format 'json', got '%s'", cfg.Log.Format)
	}
}

func TestLoad_EnvOverride(t *testing.T) {
	t.Setenv("SERVER_HOST", "127.0.0.1")
	t.Setenv("SERVER_PORT", "9090")
	t.Setenv("SERVER_READ_TIMEOUT", "60")
	t.Setenv("APP_ENV", "staging")
	t.Setenv("LOG_FORMAT", "text")

	cfg := Load()

	if cfg.Server.Host != "127.0.0.1" {
		t.Errorf("expected host '127.0.0.1', got '%s'", cfg.Server.Host)
	}
	if cfg.Server.Port != 9090 {
		t.Errorf("expected port 9090, got %d", cfg.Server.Port)
	}
	if cfg.Server.ReadTimeout != 60 {
		t.Errorf("expected read timeout 60, got %d", cfg.Server.ReadTimeout)
	}
	if cfg.Log.Level != "warn" {
		t.Errorf("expected log level 'warn', got '%s'", cfg.Log.Level)
	}
	if cfg.Log.Format != "text" {
		t.Errorf("expected log format 'text', got '%s'", cfg.Log.Format)
	}
}

func TestLoad_InvalidPort(t *testing.T) {
	t.Setenv("SERVER_PORT", "not-a-number")

	cfg := Load()

	if cfg.Server.Port != 8080 {
		t.Errorf("expected fallback port 8080, got %d", cfg.Server.Port)
	}
}

func TestServerConfig_Address(t *testing.T) {
	cfg := ServerConfig{
		Host: "localhost",
		Port: 3000,
	}

	addr := cfg.Address()

	if addr != "localhost:3000" {
		t.Errorf("expected 'localhost:3000', got '%s'", addr)
	}
}

func TestLogConfig_IsJSON(t *testing.T) {
	tests := []struct {
		format string
		want   bool
	}{
		{"json", true},
		{"JSON", true},
		{"Json", true},
		{"text", false},
		{"TEXT", false},
		{"something", false},
	}

	for _, tt := range tests {
		cfg := LogConfig{Format: tt.format}
		if got := cfg.IsJSON(); got != tt.want {
			t.Errorf("IsJSON() with format '%s' = %v, want %v", tt.format, got, tt.want)
		}
	}
}

func TestLoad_CleansUpEnv(t *testing.T) {
	t.Setenv("SERVER_PORT", "9999")

	cfg := Load()

	if cfg.Server.Port != 9999 {
		t.Errorf("expected port 9999, got %d", cfg.Server.Port)
	}

	os.Unsetenv("SERVER_PORT")

	cfg2 := Load()
	if cfg2.Server.Port != 8080 {
		t.Errorf("expected default port 8080 after unset, got %d", cfg2.Server.Port)
	}
}
