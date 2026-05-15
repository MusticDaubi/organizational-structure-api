package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	AppPort   string
	LogLevel  string
	LogFormat string
	DBHost    string
	DBPort    int
	DBUser    string
	DBPass    string
	DBName    string
	DBSSLMode string
}

func Load() *Config {
	dbPort, _ := strconv.Atoi(getEnv("DB_PORT", "5432"))

	return &Config{
		AppPort:   getEnv("APP_PORT", "8080"),
		LogLevel:  strings.ToLower(getEnv("LOG_LEVEL", "INFO")),
		LogFormat: strings.ToLower(getEnv("LOG_FORMAT", "JSON")),
		DBHost:    getEnv("DB_HOST", "localhost"),
		DBPort:    dbPort,
		DBUser:    getEnv("DB_USER", "postgres"),
		DBPass:    getEnv("DB_PASS", "postgres"),
		DBName:    getEnv("DB_NAME", "org_structure"),
		DBSSLMode: strings.ToLower(getEnv("DB_SSL_MODE", "disable")),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
