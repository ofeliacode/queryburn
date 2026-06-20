package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ClickHouseDSN    string
	TelegramBotToken string
	TelegramChatID   string
	TelegramEnabled  bool
	ScanWindow       time.Duration
	ScanInterval     time.Duration
	QueryTimeout     time.Duration
	DedupeTTL        time.Duration
	MinDurationMS    int64
	MinReadBytes     int64
	MinMemoryBytes   int64
	StatePath        string
}

func FromEnv() Config {
	return Config{
		ClickHouseDSN:    os.Getenv("CLICKHOUSE_DSN"),
		TelegramBotToken: os.Getenv("TELEGRAM_BOT_TOKEN"),
		TelegramChatID:   os.Getenv("TELEGRAM_CHAT_ID"),
		TelegramEnabled:  envBool("TELEGRAM_ENABLED", false),
		ScanWindow:       envDuration("SCAN_WINDOW", 15*time.Minute),
		ScanInterval:     envDuration("SCAN_INTERVAL", 5*time.Minute),
		QueryTimeout:     envDuration("QUERY_TIMEOUT", 30*time.Second),
		DedupeTTL:        envDuration("DEDUPE_TTL", 30*time.Minute),
		MinDurationMS:    envInt64("ALERT_MIN_DURATION_MS", 30_000),
		MinReadBytes:     envInt64("ALERT_MIN_READ_BYTES", 500_000_000_000),
		MinMemoryBytes:   envInt64("ALERT_MIN_MEMORY_BYTES", 10_000_000_000),
		StatePath:        envString("STATE_PATH", ".queryburn/state.json"),
	}
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.ClickHouseDSN) == "" {
		return errors.New("CLICKHOUSE_DSN is required")
	}
	if c.TelegramEnabled {
		if strings.TrimSpace(c.TelegramBotToken) == "" {
			return errors.New("TELEGRAM_BOT_TOKEN is required when Telegram is enabled")
		}
		if strings.TrimSpace(c.TelegramChatID) == "" {
			return errors.New("TELEGRAM_CHAT_ID is required when Telegram is enabled")
		}
	}
	return nil
}

func envString(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt64(key string, fallback int64) int64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func envBool(key string, fallback bool) bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if value == "" {
		return fallback
	}
	return value == "1" || value == "true" || value == "yes" || value == "on"
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}
