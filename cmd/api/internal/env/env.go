// Package env loads and validates configuration. Load() fails fast with a
// descriptive error listing every missing required variable, so a
// misconfigured deploy dies at startup instead of on the first request that
// happens to need the missing secret.
package env

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Environment struct {
	Env         string
	Port        string
	DatabaseDSN string

	DBMaxOpenConn     int
	DBMaxIdleConn     int
	DBConnMaxLifetime time.Duration
	DBConnMaxIdleTime time.Duration
}

func (e Environment) IsProduction() bool {
	return strings.EqualFold(e.Env, "production")
}

func Load() (Environment, error) {
	env := Environment{
		Env:               getOr("ENV", "development"),
		Port:              getOr("PORT", "8080"),
		DatabaseDSN:       os.Getenv("DATABASE_DSN"),
		DBMaxOpenConn:     getIntOr("DB_MAX_OPEN_CONN", 20),
		DBMaxIdleConn:     getIntOr("DB_MAX_IDLE_CONN", 10),
		DBConnMaxLifetime: getDurationOr("DB_CONN_MAX_LIFETIME", 30*time.Minute),
		DBConnMaxIdleTime: getDurationOr("DB_CONN_MAX_IDLE_TIME", 10*time.Minute),
	}

	var missing []string
	if env.DatabaseDSN == "" {
		missing = append(missing, "DATABASE_DSN")
	}
	if len(missing) > 0 {
		return Environment{}, fmt.Errorf("missing required env var(s): %s", strings.Join(missing, ", "))
	}

	return env, nil
}

func getOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getIntOr(key string, fallback int) int {
	v, err := strconv.Atoi(os.Getenv(key))
	if err != nil {
		return fallback
	}
	return v
}

func getDurationOr(key string, fallback time.Duration) time.Duration {
	v, err := time.ParseDuration(os.Getenv(key))
	if err != nil {
		return fallback
	}
	return v
}
