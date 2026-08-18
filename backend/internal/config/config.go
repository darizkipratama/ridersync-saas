package config

import (
	"os"
)

type Config struct {
	DatabaseURL     string
	RedisURL        string
	JWTSecret       string
	JWTExpiration   int
	ServerPort      string
	Environment     string
	StripeSecretKey string
	StripePublicKey string
	MapboxToken     string
}

func LoadConfig() *Config {
	env := getEnv("ENVIRONMENT", "development")

	return &Config{
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://ridesync:ridesync@localhost:5432/ridesync?sslmode=disable"),
		RedisURL:        getEnv("REDIS_URL", "redis://localhost:6379/0"),
		JWTSecret:       getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		JWTExpiration:   24, // hours
		ServerPort:      getEnv("PORT", "8080"),
		Environment:     env,
		StripeSecretKey: getEnv("STRIPE_SECRET_KEY", ""),
		StripePublicKey: getEnv("STRIPE_PUBLIC_KEY", ""),
		MapboxToken:     getEnv("MAPBOX_TOKEN", ""),
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
