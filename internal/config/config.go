package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv     string
	HTTPPort   string

	UserServiceURL    string
	ProjectServiceURL string
	TaskServiceURL    string

	JWTPublicKeyPath string

	RateLimitMax        int
	RateLimitExpiration time.Duration
}

func Load() *Config {
	_ = godotenv.Load()

	rlMax, _ := strconv.Atoi(getEnv("RATE_LIMIT_MAX", "100"))
	rlExp, _ := time.ParseDuration(getEnv("RATE_LIMIT_EXPIRATION", "1m"))

	return &Config{
		AppEnv:              getEnv("APP_ENV", "development"),
		HTTPPort:            getEnv("HTTP_PORT", "8000"),
		UserServiceURL:      getEnv("USER_SERVICE_URL", "http://localhost:3001"),
		ProjectServiceURL:   getEnv("PROJECT_SERVICE_URL", "http://localhost:3002"),
		TaskServiceURL:      getEnv("TASK_SERVICE_URL", "http://localhost:3003"),
		JWTPublicKeyPath:    getEnv("JWT_PUBLIC_KEY_PATH", "./keys/public.pem"),
		RateLimitMax:        rlMax,
		RateLimitExpiration: rlExp,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
