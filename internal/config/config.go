package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	BridgeHost            string
	BridgePort            int
	BridgeScheme          string
	TLSCertFile           string
	TLSKeyFile            string
	BridgeAPIKey          string
	AllowedOrigins        []string
	BackendBaseURL        string
	BackendToken          string
	TenantMode            string
	TenantHeader          string
	TenantKey             string
	ConfigSyncIntervalSec int
	DBPath                string
	PrintTimeoutMS        int
	PrintRetries          int
}

func Load() (Config, error) {
	cfg := Config{
		BridgeHost:            getEnv("BRIDGE_HOST", "0.0.0.0"),
		BridgePort:            getIntEnv("BRIDGE_PORT", 17890),
		BridgeScheme:          strings.ToLower(getEnv("BRIDGE_SCHEME", "http")),
		TLSCertFile:           getEnv("TLS_CERT_FILE", ""),
		TLSKeyFile:            getEnv("TLS_KEY_FILE", ""),
		BridgeAPIKey:          getEnv("BRIDGE_API_KEY", ""),
		AllowedOrigins:        parseCSV(getEnv("ALLOWED_ORIGINS", "")),
		BackendBaseURL:        strings.TrimRight(getEnv("BACKEND_BASE_URL", ""), "/"),
		BackendToken:          getEnv("BACKEND_TOKEN", ""),
		TenantMode:            strings.ToLower(getEnv("TENANT_MODE", "subdomain")),
		TenantHeader:          getEnv("TENANT_HEADER", "X-Tenant"),
		TenantKey:             getEnv("TENANT_KEY", ""),
		ConfigSyncIntervalSec: getIntEnv("CONFIG_SYNC_INTERVAL_SEC", 60),
		DBPath:                getEnv("DB_PATH", "./bridge.db"),
		PrintTimeoutMS:        getIntEnv("PRINT_TIMEOUT_MS", 3000),
		PrintRetries:          getIntEnv("PRINT_RETRIES", 3),
	}

	if cfg.BridgeAPIKey == "" {
		return Config{}, fmt.Errorf("BRIDGE_API_KEY is required")
	}
	if cfg.BridgeScheme != "http" && cfg.BridgeScheme != "https" {
		return Config{}, fmt.Errorf("BRIDGE_SCHEME must be http or https")
	}
	if cfg.BridgeScheme == "https" && (cfg.TLSCertFile == "" || cfg.TLSKeyFile == "") {
		return Config{}, fmt.Errorf("TLS_CERT_FILE and TLS_KEY_FILE are required when BRIDGE_SCHEME=https")
	}
	if cfg.PrintTimeoutMS <= 0 {
		return Config{}, fmt.Errorf("PRINT_TIMEOUT_MS must be > 0")
	}
	if cfg.PrintRetries <= 0 {
		return Config{}, fmt.Errorf("PRINT_RETRIES must be > 0")
	}
	if cfg.ConfigSyncIntervalSec <= 0 {
		return Config{}, fmt.Errorf("CONFIG_SYNC_INTERVAL_SEC must be > 0")
	}
	return cfg, nil
}

func (c Config) Address() string {
	return fmt.Sprintf("%s:%d", c.BridgeHost, c.BridgePort)
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return trimQuotes(value)
}

func getIntEnv(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	n, err := strconv.Atoi(trimQuotes(value))
	if err != nil {
		return fallback
	}
	return n
}

func parseCSV(raw string) []string {
	raw = trimQuotes(raw)
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item == "" {
			continue
		}
		out = append(out, item)
	}
	return out
}

func trimQuotes(s string) string {
	return strings.Trim(strings.TrimSpace(s), "`\"")
}
