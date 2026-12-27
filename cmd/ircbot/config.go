package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds the settings read from the config file.
type Config struct {
	Server         string
	SSL            bool
	SSLVerify      bool
	Channel        string
	Nick           string
	Ident          string
	Auth           string
	Account        string
	Password       string
	ReconnectDelay time.Duration
}

// loadConfig reads "key = value" lines from path. Optional keys have defaults.
func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	cfg := &Config{
		SSL:            true,
		Ident:          "linkbot",
		Auth:           AuthNone,
		ReconnectDelay: 30 * time.Second,
	}

	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		// Trailing comments are not supported: channel names start with #.
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, found := strings.Cut(line, "=")
		if !found {
			return nil, fmt.Errorf("%s:%d: expected key = value", path, i+1)
		}

		err := cfg.set(strings.TrimSpace(key), strings.TrimSpace(value))
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, i+1, err)
		}
	}

	if cfg.Server == "" || cfg.Channel == "" || cfg.Nick == "" {
		return nil, fmt.Errorf(
			"%s: server, channel and nick are required", path)
	}
	if cfg.Auth != AuthNone && cfg.Password == "" {
		return nil, fmt.Errorf(
			"%s: auth = %s needs a password", path, cfg.Auth)
	}
	if cfg.Account == "" {
		cfg.Account = cfg.Nick
	}

	return cfg, nil
}

// set assigns a single config value by its key.
func (c *Config) set(key, value string) error {
	if value == "" {
		return fmt.Errorf("%s: empty value", key)
	}

	var err error
	switch key {
	case "server":
		c.Server = value
	case "ssl":
		c.SSL, err = strconv.ParseBool(value)
	case "ssl_verify":
		c.SSLVerify, err = strconv.ParseBool(value)
	case "channel":
		c.Channel = value
	case "nick":
		c.Nick = value
	case "ident":
		c.Ident = value
	case "auth":
		c.Auth = value
		if value != AuthNone && value != AuthSASL && value != AuthNickServ {
			err = fmt.Errorf("must be none, sasl or nickserv")
		}
	case "account":
		c.Account = value
	case "password":
		c.Password = value
	case "reconnect_delay":
		c.ReconnectDelay, err = time.ParseDuration(value)
		// Without a delay the bot would hammer the server.
		if err == nil && c.ReconnectDelay < time.Second {
			err = fmt.Errorf("must be at least 1s")
		}
	default:
		return fmt.Errorf("unknown key %q", key)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}

	return nil
}
