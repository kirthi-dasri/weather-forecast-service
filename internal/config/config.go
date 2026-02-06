package config

import (
    "fmt"
    "os"
    "time"
)

type Config struct {
    Server      string
    NWSBaseURL  string
    HTTPTimeout time.Duration
}

func Load() (*Config, error) {
    cfg := &Config{
        Server:      getEnv("SERVER", ":8080"),
        NWSBaseURL:  getEnv("NWS_BASE_URL", "https://api.weather.gov"),
        HTTPTimeout: getDurationEnv("HTTP_TIMEOUT", 30*time.Second),
    }

    if cfg.Server == "" {
        return nil, fmt.Errorf("SERVER cannot be empty")
    }
    if cfg.NWSBaseURL == "" {
        return nil, fmt.Errorf("NWS_BASE_URL cannot be empty")
    }
    if cfg.HTTPTimeout <= 0 {
        return nil, fmt.Errorf("HTTP_TIMEOUT must be positive")
    }

    return cfg, nil
}

func getEnv(key, defaultVal string) string {
    if val := os.Getenv(key); val != "" {
        return val
    }
    return defaultVal
}

func getDurationEnv(key string, defaultVal time.Duration) time.Duration {
    if val := os.Getenv(key); val != "" {
        if d, err := time.ParseDuration(val); err == nil {
            return d
        }
    }
    return defaultVal
}