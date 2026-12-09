package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort       string
	AppEnv        string
	PostgresHost  string
	PostgresPort  string
	PostgresUser  string
	PostgresPass  string
	PostgresDB    string
	PostgresSSL   string
	RedisAddr     string
	RedisPassword string
	RedisDB       int
	RedisCacheTTL time.Duration
}

func Load() (Config, error) {
	// Loads .env locally. In Docker or production, settings can come
	// from environment variables supplied by the runtime.
	_ = godotenv.Load()

	redisDB, err := strconv.Atoi(getEnv("REDIS_DB", "0"))
	if err != nil {
		return Config{}, fmt.Errorf("REDIS_DB must be an integer: %w", err)
	}

	cacheTTL, err := time.ParseDuration(getEnv("REDIS_CACHE_TTL", "5m"))
	if err != nil {
		return Config{}, fmt.Errorf(
			"REDIS_CACHE_TTL must be a duration such as 5m: %w",
			err,
		)
	}

	return Config{
		AppPort:       getEnv("APP_PORT", "8080"),
		AppEnv:        getEnv("APP_ENV", "development"),
		PostgresHost:  getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort:  getEnv("POSTGRES_PORT", "5432"),
		PostgresUser:  getEnv("POSTGRES_USER", "appuser"),
		PostgresPass:  getEnv("POSTGRES_PASSWORD", "apppassword"),
		PostgresDB:    getEnv("POSTGRES_DB", "appdb"),
		PostgresSSL:   getEnv("POSTGRES_SSLMODE", "disable"),
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", "apppassword"),
		RedisDB:       redisDB,
		RedisCacheTTL: cacheTTL,
	}, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}

	return fallback
}
