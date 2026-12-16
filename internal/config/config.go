// Package config loads and validates runtime environment configuration for the mailer service.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds typed runtime settings for the HTTP API and SMTP mailer.
type Config struct {
	Port           string
	SMTPHost       string
	SMTPPort       int
	SMTPUser       string
	SMTPPass       string
	SMTPFrom       string
	SMTPTo         string
	AllowedOrigins []string
	RateLimitRPM   int
	DryRun         bool
}

// Load reads environment variables (optionally seeded from .env in local dev) and validates them.
func Load() (Config, error) {
	_ = godotenv.Load()

	dryRun, err := parseBoolEnv("DRY_RUN", false)
	if err != nil {
		return Config{}, err
	}

	port := getEnvOrDefault("PORT", "8080")
	if _, err := strconv.Atoi(port); err != nil {
		return Config{}, fmt.Errorf("invalid PORT %q: %w", port, err)
	}

	smtpPort, err := parseIntEnv("SMTP_PORT", 587)
	if err != nil {
		return Config{}, err
	}
	if smtpPort != 465 && smtpPort != 587 && smtpPort != 25 && smtpPort != 1025 {
		return Config{}, fmt.Errorf("unsupported SMTP_PORT %d: expected 465, 587, 25, or 1025", smtpPort)
	}

	rateLimitRPM, err := parseIntEnv("RATE_LIMIT_RPM", 5)
	if err != nil {
		return Config{}, err
	}
	if rateLimitRPM < 1 {
		return Config{}, fmt.Errorf("RATE_LIMIT_RPM must be >= 1, got %d", rateLimitRPM)
	}

	cfg := Config{
		Port:           port,
		SMTPHost:       strings.TrimSpace(os.Getenv("SMTP_HOST")),
		SMTPPort:       smtpPort,
		SMTPUser:       strings.TrimSpace(os.Getenv("SMTP_USER")),
		SMTPPass:       os.Getenv("SMTP_PASS"),
		SMTPFrom:       strings.TrimSpace(os.Getenv("SMTP_FROM")),
		SMTPTo:         strings.TrimSpace(os.Getenv("SMTP_TO")),
		AllowedOrigins: parseCSVEnv("ALLOWED_ORIGINS", []string{"https://www.funky-monkeys.show", "http://localhost:1313", "http://localhost:8080"}),
		RateLimitRPM:   rateLimitRPM,
		DryRun:         dryRun,
	}

	if !cfg.DryRun {
		if cfg.SMTPHost == "" {
			return Config{}, fmt.Errorf("SMTP_HOST is required when DRY_RUN is false")
		}
		if cfg.SMTPFrom == "" {
			return Config{}, fmt.Errorf("SMTP_FROM is required when DRY_RUN is false")
		}
		if cfg.SMTPTo == "" {
			return Config{}, fmt.Errorf("SMTP_TO is required when DRY_RUN is false")
		}
	}

	return cfg, nil
}

func getEnvOrDefault(key, fallback string) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	return val
}

func parseIntEnv(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	val, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: %w", key, raw, err)
	}
	return val, nil
}

func parseBoolEnv(key string, fallback bool) (bool, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	val, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("invalid %s %q: %w", key, raw, err)
	}
	return val, nil
}

func parseCSVEnv(key string, fallback []string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}
