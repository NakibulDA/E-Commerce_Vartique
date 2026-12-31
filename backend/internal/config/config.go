// Package config loads all runtime configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env             string
	Port            string
	DatabaseURL     string
	JWTSecret       string
	AccessTTL       time.Duration
	RefreshTTL      time.Duration
	CORSOrigins     []string
	UploadDir       string
	StaticDir       string
	StripeSecretKey string
	StripePublicKey string
	StripeWebhook   string
	AdminEmail      string
	AdminPassword   string
	AutoMigrate     bool
	TrustedProxies  []string
}

func get(k, def string) string {
	if v, ok := os.LookupEnv(k); ok && v != "" {
		return v
	}
	return def
}

func dur(k string, def time.Duration) time.Duration {
	if d, err := time.ParseDuration(get(k, "")); err == nil {
		return d
	}
	return def
}

func list(k string) []string {
	out := []string{}
	for _, s := range strings.Split(get(k, ""), ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// Load reads the configuration and validates required production settings.
func Load() (*Config, error) {
	c := &Config{
		Env:             get("APP_ENV", "development"),
		Port:            get("PORT", "8080"),
		DatabaseURL:     get("DATABASE_URL", ""),
		JWTSecret:       get("JWT_SECRET", ""),
		AccessTTL:       dur("JWT_ACCESS_TTL", 15*time.Minute),
		RefreshTTL:      dur("JWT_REFRESH_TTL", 7*24*time.Hour),
		CORSOrigins:     list("CORS_ORIGINS"),
		UploadDir:       get("UPLOAD_DIR", "./uploads"),
		StaticDir:       get("STATIC_DIR", ""),
		StripeSecretKey: get("STRIPE_SECRET_KEY", ""),
		StripePublicKey: get("STRIPE_PUBLISHABLE_KEY", ""),
		StripeWebhook:   get("STRIPE_WEBHOOK_SECRET", ""),
		AdminEmail:      get("ADMIN_EMAIL", ""),
		AdminPassword:   get("ADMIN_PASSWORD", ""),
		TrustedProxies:  list("TRUSTED_PROXIES"),
	}
	c.AutoMigrate, _ = strconv.ParseBool(get("AUTO_MIGRATE", "true"))
	if c.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if len(c.JWTSecret) < 32 {
		if c.IsProd() {
			return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters in production")
		}
		c.JWTSecret = "dev-only-insecure-secret-change-me-0123456789"
	}
	return c, nil
}

func (c *Config) IsProd() bool { return c.Env == "production" }

// PaymentProvider is "stripe" when keys are configured, otherwise the test-mode "mock" provider.
func (c *Config) PaymentProvider() string {
	if c.StripeSecretKey != "" {
		return "stripe"
	}
	return "mock"
}
