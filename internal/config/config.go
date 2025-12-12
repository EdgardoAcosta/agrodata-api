package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds application configuration loaded from environment variables.
type Config struct {
	AppPort     string
	DBDriver    string
	DBSource    string
	JWTSecret   string
	TokenTTL    time.Duration
	LogLevel    string
	AdminUser   string
	AdminPass   string
	CacheDriver string
	RedisAddr   string
	RedisPass   string
	RedisDB     int
}

// Load builds a Config instance using environment variables with sensible defaults.
func Load() Config {
	return Config{
		AppPort:     getEnv("APP_PORT", "8883"),
		DBDriver:    getEnv("DB_DRIVER", "sqlite"),
		DBSource:    getEnv("DB_SOURCE", "file:./db/agrodata.db?_foreign_keys=on"),
		JWTSecret:   getEnv("JWT_SECRET", "change-me"),
		TokenTTL:    parseDuration(getEnv("JWT_TTL", "24h")),
		LogLevel:    getEnv("LOG_LEVEL", "warn"),
		AdminUser:   getEnv("ADMIN_USERNAME", "admin"),
		AdminPass:   getEnv("ADMIN_PASSWORD", "admin"),
		CacheDriver: getEnv("CACHE_DRIVER", "memory"),
		RedisAddr:   getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPass:   getEnv("REDIS_PASSWORD", ""),
		RedisDB:     parseInt(getEnv("REDIS_DB", "0")),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func parseDuration(raw string) time.Duration {
	d, err := time.ParseDuration(raw)
	if err == nil {
		return d
	}
	seconds, err := strconv.Atoi(raw)
	if err != nil {
		return 24 * time.Hour
	}
	return time.Duration(seconds) * time.Second
}

func parseInt(raw string) int {
	val, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return val
}
