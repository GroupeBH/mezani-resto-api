package config

import (
	"errors"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv         string
	HTTPHost       string
	HTTPPort       string
	DatabaseURL    string
	APIKeys        map[string]struct{}
	AdminTokens    map[string]struct{}
	PlatformTokens map[string]struct{}
	PaymentSandbox PaymentSandboxConfig
	Redis          RedisConfig
	RestaurantAuth RestaurantAuthConfig
	LogLevel       slog.Level
}

type PaymentSandboxConfig struct {
	Enabled bool
}

type RedisConfig struct {
	Enabled   bool
	Addr      string
	Password  string
	DB        int
	KeyPrefix string
	CacheTTL  time.Duration
}

type RestaurantAuthConfig struct {
	JWTSecret           string
	JWTIssuer           string
	AccessTokenTTL      time.Duration
	RefreshTokenTTL     time.Duration
	RegistrationCodeTTL time.Duration
}

func Load() Config {
	loadDotEnv(".env")

	appEnv := env("APP_ENV", "development")

	return Config{
		AppEnv:         appEnv,
		HTTPHost:       env("HTTP_HOST", "0.0.0.0"),
		HTTPPort:       env("HTTP_PORT", "8080"),
		DatabaseURL:    env("DATABASE_URL", ""),
		APIKeys:        parseSet(os.Getenv("API_KEYS")),
		AdminTokens:    parseSet(os.Getenv("ADMIN_TOKENS")),
		PlatformTokens: parseSet(os.Getenv("PLATFORM_ADMIN_TOKENS")),
		PaymentSandbox: PaymentSandboxConfig{
			Enabled: envBool("PAYMENT_SANDBOX_ENABLED", !strings.EqualFold(appEnv, "production")),
		},
		Redis: RedisConfig{
			Enabled:   envBool("REDIS_ENABLED", false),
			Addr:      env("REDIS_ADDR", "localhost:6379"),
			Password:  os.Getenv("REDIS_PASSWORD"),
			DB:        envInt("REDIS_DB", 0),
			KeyPrefix: env("REDIS_KEY_PREFIX", "mezani:resto"),
			CacheTTL:  envDuration("REDIS_CACHE_TTL", 5*time.Minute),
		},
		RestaurantAuth: RestaurantAuthConfig{
			JWTSecret:           env("JWT_SECRET", ""),
			JWTIssuer:           env("JWT_ISSUER", "mezani-resto-api"),
			AccessTokenTTL:      envDuration("JWT_ACCESS_TOKEN_TTL", 15*time.Minute),
			RefreshTokenTTL:     envDuration("JWT_REFRESH_TOKEN_TTL", 7*24*time.Hour),
			RegistrationCodeTTL: envDuration("RESTAURANT_REGISTRATION_CODE_TTL", 15*time.Minute),
		},
		LogLevel: logLevel(appEnv),
	}
}

func (c Config) HTTPAddr() string {
	return c.HTTPHost + ":" + c.HTTPPort
}

func (c Config) Validate() error {
	if strings.EqualFold(strings.TrimSpace(c.AppEnv), "production") && strings.TrimSpace(c.RestaurantAuth.JWTSecret) == "" {
		return errors.New("JWT_SECRET is required in production")
	}
	if strings.EqualFold(strings.TrimSpace(c.AppEnv), "production") && c.PaymentSandbox.Enabled {
		return errors.New("PAYMENT_SANDBOX_ENABLED must be false in production")
	}
	return nil
}

func env(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func loadDotEnv(path string) {
	content, err := os.ReadFile(path)
	if err != nil {
		return
	}

	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key == "" || os.Getenv(key) != "" {
			continue
		}

		_ = os.Setenv(key, value)
	}
}

func parseSet(raw string) map[string]struct{} {
	values := make(map[string]struct{})
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			values[item] = struct{}{}
		}
	}
	return values
}

func envBool(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func logLevel(appEnv string) slog.Level {
	if appEnv == "development" || appEnv == "local" {
		return slog.LevelDebug
	}
	return slog.LevelInfo
}
