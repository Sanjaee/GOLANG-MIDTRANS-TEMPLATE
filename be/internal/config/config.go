package config

import (
	"os"
)

type Config struct {
	ServerKey   string
	ClientKey   string
	Environment string
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	DBSSLMode   string
	Port        string
}

func Load() *Config {
	return &Config{
		ServerKey:   getEnv("MIDTRANS_SERVER_KEY", ""),
		ClientKey:   getEnv("MIDTRANS_CLIENT_KEY", ""),
		Environment: getEnv("MIDTRANS_ENV", "sandbox"),
		DBHost:      getEnv("DB_HOST", "localhost"),
		DBPort:      getEnv("DB_PORT", "5432"),
		DBUser:      getEnv("DB_USER", "postgres"),
		DBPassword:  getEnv("DB_PASSWORD", "postgres"),
		DBName:      getEnv("DB_NAME", "gosnap"),
		DBSSLMode:   getEnv("DB_SSLMODE", "disable"),
		Port:        getEnv("PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
