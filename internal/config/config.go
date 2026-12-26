package config

import (
	"os"
	"strings"
)

type Config struct {
	Environment  string
	HTTPAddr     string
	DatabaseURL  string
	RedisURL     string
	KafkaBrokers []string
	JWTSecret    string
	OIDCJWKSURL  string
	OIDCIssuer   string
	OIDCAudience string
	OTLPEndpoint string
}

func Load() Config {
	brokers := strings.Split(get("KAFKA_BROKERS", "localhost:19092"), ",")
	return Config{
		HTTPAddr:     get("HTTP_ADDR", ":8080"),
		DatabaseURL:  get("DATABASE_URL", "postgres://pricera:pricera@localhost:5432/pricera?sslmode=disable"),
		RedisURL:     get("REDIS_URL", "redis://localhost:6379/0"),
		JWTSecret:    os.Getenv("JWT_SECRET"),
		OIDCJWKSURL:  os.Getenv("OIDC_JWKS_URL"),
		OIDCIssuer:   os.Getenv("OIDC_ISSUER"),
		OIDCAudience: os.Getenv("OIDC_AUDIENCE"),
		OTLPEndpoint: os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"),
		KafkaBrokers: brokers,
		Environment:  get("APP_ENV", "development"),
	}
}

func get(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
