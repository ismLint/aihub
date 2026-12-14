package config

import (
	"encoding/base64"
	"fmt"
	"os"
	"time"
)

type Config struct {
	AppEnv                string
	HTTPAddr              string
	DatabaseURL           string
	JWTSecret             string
	ProviderEncryptionKey []byte
	JWTIssuer             string
	JWTAudience           string
	AccessTokenTTL        time.Duration
	RefreshTokenTTL       time.Duration
	ProviderHTTPTimeout   time.Duration
	ProviderStreamTimeout time.Duration
	HTTPReadTimeout       time.Duration
	HTTPReadHeaderTimeout time.Duration
	HTTPWriteTimeout      time.Duration
	HTTPIdleTimeout       time.Duration
	HTTPShutdownTimeout   time.Duration
}

func Load() (Config, error) {
	c := Config{
		AppEnv:      valueOrDefault("APP_ENV", "development"),
		HTTPAddr:    valueOrDefault("HTTP_ADDR", ":8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		JWTIssuer:   valueOrDefault("JWT_ISSUER", "aihub-api"),
		JWTAudience: valueOrDefault("JWT_AUDIENCE", "aihub-client"),
	}
	if c.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if c.HTTPAddr == "" {
		return Config{}, fmt.Errorf("HTTP_ADDR must not be empty")
	}
	if len([]byte(c.JWTSecret)) < 32 {
		return Config{}, fmt.Errorf("JWT_SECRET must be at least 32 bytes")
	}
	if c.JWTIssuer == "" || c.JWTAudience == "" {
		return Config{}, fmt.Errorf("JWT_ISSUER and JWT_AUDIENCE must not be empty")
	}
	providerKey, decodeErr := base64.StdEncoding.DecodeString(os.Getenv("PROVIDER_ENCRYPTION_KEY"))
	if decodeErr != nil || len(providerKey) != 32 {
		return Config{}, fmt.Errorf("PROVIDER_ENCRYPTION_KEY must be valid Base64 encoding of exactly 32 bytes")
	}
	c.ProviderEncryptionKey = providerKey

	var err error
	if c.HTTPReadTimeout, err = duration("HTTP_READ_TIMEOUT", 5*time.Second); err != nil {
		return Config{}, err
	}
	if c.HTTPReadHeaderTimeout, err = duration("HTTP_READ_HEADER_TIMEOUT", 2*time.Second); err != nil {
		return Config{}, err
	}
	if c.HTTPWriteTimeout, err = duration("HTTP_WRITE_TIMEOUT", 10*time.Second); err != nil {
		return Config{}, err
	}
	if c.HTTPIdleTimeout, err = duration("HTTP_IDLE_TIMEOUT", 60*time.Second); err != nil {
		return Config{}, err
	}
	if c.HTTPShutdownTimeout, err = duration("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second); err != nil {
		return Config{}, err
	}
	if c.AccessTokenTTL, err = duration("ACCESS_TOKEN_TTL", 15*time.Minute); err != nil {
		return Config{}, err
	}
	if c.RefreshTokenTTL, err = duration("REFRESH_TOKEN_TTL", 30*24*time.Hour); err != nil {
		return Config{}, err
	}
	if c.ProviderHTTPTimeout, err = duration("PROVIDER_HTTP_TIMEOUT", 30*time.Second); err != nil {
		return Config{}, err
	}
	if c.ProviderStreamTimeout, err = duration("PROVIDER_STREAM_TIMEOUT", 5*time.Minute); err != nil {
		return Config{}, err
	}
	return c, nil
}

func valueOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func duration(key string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid duration: %w", key, err)
	}
	if parsed <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", key)
	}
	return parsed, nil
}
