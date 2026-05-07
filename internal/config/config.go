package config

import (
	"fmt"
	"os"
	"strings"

	"tui-godaddy-cname/internal/api"
)

func Load() api.Config {
	cfg := api.Config{
		APIKey:    getEnv("GODADDY_API_KEY", ""),
		APISecret: getEnv("GODADDY_API_SECRET", ""),
		BaseURL:   getEnv("GODADDY_BASE_URL", "https://api.godaddy.com"),
	}

	if cfg.APIKey != "" {
		fmt.Fprintf(os.Stderr, "✓ Loaded GODADDY_API_KEY (%s...)\n", cfg.APIKey[:8])
	} else {
		fmt.Fprintf(os.Stderr, "✗ GODADDY_API_KEY not found\n")
	}
	if cfg.APISecret != "" {
		fmt.Fprintf(os.Stderr, "✓ Loaded GODADDY_API_SECRET (%d chars)\n", len(cfg.APISecret))
	} else {
		fmt.Fprintf(os.Stderr, "✗ GODADDY_API_SECRET not found\n")
	}

	return cfg
}

func IsValid(cfg api.Config) bool {
	return cfg.APIKey != "" && cfg.APISecret != ""
}

func getEnv(key, defaultVal string) string {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	return strings.TrimSpace(val)
}
