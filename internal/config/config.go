package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Server ServerConfig
	Log    LogConfig
}

type ServerConfig struct {
	Host            string
	Port            int
	ReadTimeout     int
	WriteTimeout    int
	ShutdownTimeout int
}

type LogConfig struct {
	Level  string
	Format string
}

func Load() *Config {
	appEnv := getEnv("APP_ENV", "dev")
	return &Config{
		Server: ServerConfig{
			Host:            getEnv("SERVER_HOST", "0.0.0.0"),
			Port:            getEnvInt("SERVER_PORT", 8080),
			ReadTimeout:     getEnvInt("SERVER_READ_TIMEOUT", 30),
			WriteTimeout:    getEnvInt("SERVER_WRITE_TIMEOUT", 30),
			ShutdownTimeout: getEnvInt("SERVER_SHUTDOWN_TIMEOUT", 30),
		},
		Log: LogConfig{
			Level:  logLevelFromEnv(appEnv),
			Format: getEnv("LOG_FORMAT", "json"),
		},
	}
}

func logLevelFromEnv(appEnv string) string {
	switch strings.ToLower(appEnv) {
	case "prod", "production":
		return "error"
	case "staging":
		return "warn"
	default:
		return "debug"
	}
}

func (s ServerConfig) Address() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

func (l LogConfig) IsJSON() bool {
	return strings.ToLower(l.Format) == "json"
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
