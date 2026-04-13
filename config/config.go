// Package config handles JSON configuration file parsing for go-httpmon.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Endpoint represents a single HTTP endpoint to monitor.
type Endpoint struct {
	// URL is the HTTP(S) address to check.
	URL string `json:"url"`

	// Name is an optional human-readable label for the endpoint.
	Name string `json:"name,omitempty"`

	// Method is the HTTP method to use (default: GET).
	Method string `json:"method,omitempty"`

	// Timeout is the per-request timeout as a duration string (e.g. "5s").
	Timeout string `json:"timeout,omitempty"`

	// ExpectStatus is the expected HTTP status code (default: 200).
	ExpectStatus int `json:"expect_status,omitempty"`
}

// Config holds the full monitoring configuration loaded from a JSON file.
type Config struct {
	// Endpoints is the list of HTTP endpoints to monitor.
	Endpoints []Endpoint `json:"endpoints"`

	// Interval is the check interval as a duration string (e.g. "10s").
	Interval string `json:"interval,omitempty"`

	// Timeout is the default per-request timeout as a duration string.
	Timeout string `json:"timeout,omitempty"`
}

// ParsedEndpoint is an Endpoint with durations resolved to time.Duration.
type ParsedEndpoint struct {
	URL          string
	Name         string
	Method       string
	Timeout      time.Duration
	ExpectStatus int
}

// Load reads and parses a JSON configuration file from the given path.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	if len(cfg.Endpoints) == 0 {
		return nil, fmt.Errorf("config file must contain at least one endpoint")
	}

	return &cfg, nil
}

// ParseEndpoints converts raw config endpoints into ParsedEndpoints with
// resolved durations and defaults applied.
func ParseEndpoints(cfg *Config, defaultTimeout time.Duration) ([]ParsedEndpoint, error) {
	globalTimeout := defaultTimeout
	if cfg.Timeout != "" {
		d, err := time.ParseDuration(cfg.Timeout)
		if err != nil {
			return nil, fmt.Errorf("invalid global timeout %q: %w", cfg.Timeout, err)
		}
		globalTimeout = d
	}

	parsed := make([]ParsedEndpoint, 0, len(cfg.Endpoints))
	for _, ep := range cfg.Endpoints {
		p := ParsedEndpoint{
			URL:          ep.URL,
			Name:         ep.Name,
			Method:       ep.Method,
			Timeout:      globalTimeout,
			ExpectStatus: ep.ExpectStatus,
		}

		if p.URL == "" {
			return nil, fmt.Errorf("endpoint URL must not be empty")
		}
		if p.Name == "" {
			p.Name = p.URL
		}
		if p.Method == "" {
			p.Method = "GET"
		}
		if p.ExpectStatus == 0 {
			p.ExpectStatus = 200
		}

		if ep.Timeout != "" {
			d, err := time.ParseDuration(ep.Timeout)
			if err != nil {
				return nil, fmt.Errorf("invalid timeout %q for %s: %w", ep.Timeout, p.Name, err)
			}
			p.Timeout = d
		}

		parsed = append(parsed, p)
	}

	return parsed, nil
}

// ParseInterval resolves the interval string from config to a time.Duration.
// Returns the defaultInterval if the config interval is empty.
func ParseInterval(cfg *Config, defaultInterval time.Duration) (time.Duration, error) {
	if cfg.Interval == "" {
		return defaultInterval, nil
	}
	d, err := time.ParseDuration(cfg.Interval)
	if err != nil {
		return 0, fmt.Errorf("invalid interval %q: %w", cfg.Interval, err)
	}
	if d < 1*time.Second {
		return 0, fmt.Errorf("interval must be at least 1s, got %s", d)
	}
	return d, nil
}
