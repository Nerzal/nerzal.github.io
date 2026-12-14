// Package db opens database clients from connection strings.
package db

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrInvalidDSN is wrapped by every error that [Parse] returns.
var ErrInvalidDSN = errors.New("db: invalid dsn")

// Config is a parsed connection string.
type Config struct {
	Host string
	Port int
}

// Parse parses "host:port". Bad input is reported as an error that wraps [ErrInvalidDSN].
func Parse(dsn string) (Config, error) {
	host, portText, found := strings.Cut(dsn, ":")
	if !found {
		return Config{}, fmt.Errorf("%w: %q must look like host:port", ErrInvalidDSN, dsn)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		return Config{}, fmt.Errorf("%w: port %q: %w", ErrInvalidDSN, portText, err)
	}
	return Config{Host: host, Port: port}, nil
}

// MustParse is like [Parse] but panics on bad input. Use it only for constants in package-level
// variables, where a typo should stop the program at start-up.
func MustParse(dsn string) Config {
	config, err := Parse(dsn)
	if err != nil {
		panic(err)
	}
	return config
}

// Deprecated: use [Parse], which returns an error instead of panicking.
func ParseDSN(dsn string) Config { return MustParse(dsn) }
