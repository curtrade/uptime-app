package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Address, DatabaseURL, JWTSecret string
	Origins                         map[string]bool
	AccessTTL, RefreshTTL           time.Duration
	CookieSecure                    bool
}

func value(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
func Load() (Config, error) {
	c := Config{Address: value("ADDRESS", ":8080"), DatabaseURL: os.Getenv("DATABASE_URL"), JWTSecret: os.Getenv("JWT_SECRET"), Origins: map[string]bool{}}
	if c.DatabaseURL == "" || len(c.JWTSecret) < 32 {
		return c, fmt.Errorf("DATABASE_URL and JWT_SECRET (at least 32 bytes) are required")
	}
	var err error
	if c.AccessTTL, err = time.ParseDuration(value("ACCESS_TTL", "24h")); err != nil || c.AccessTTL <= 0 {
		return c, fmt.Errorf("invalid ACCESS_TTL")
	}
	if c.RefreshTTL, err = time.ParseDuration(value("REFRESH_TTL", "720h")); err != nil || c.RefreshTTL < time.Second || c.RefreshTTL > 365*24*time.Hour {
		return c, fmt.Errorf("invalid REFRESH_TTL")
	}
	if c.CookieSecure, err = strconv.ParseBool(value("COOKIE_SECURE", "true")); err != nil {
		return c, fmt.Errorf("invalid COOKIE_SECURE")
	}
	for _, origin := range strings.Split(os.Getenv("ALLOWED_ORIGINS"), ",") {
		origin = strings.TrimSpace(origin)
		u, e := url.Parse(origin)
		if e != nil || u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
			return c, fmt.Errorf("invalid ALLOWED_ORIGINS entry %q", origin)
		}
		c.Origins[origin] = true
	}
	return c, nil
}
