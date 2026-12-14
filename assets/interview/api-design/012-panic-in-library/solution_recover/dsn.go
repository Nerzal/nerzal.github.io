// Package db opens database clients from connection strings.
package db

import (
	"strconv"
	"strings"
)

// Config is a parsed connection string.
type Config struct {
	Host string
	Port int
}

// ParseDSN parses "host:port". Bad input yields the zero Config.
func ParseDSN(dsn string) (config Config) {
	defer func() { _ = recover() }()
	host, portText, found := strings.Cut(dsn, ":")
	if !found {
		panic("db: dsn must look like host:port")
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		panic(err)
	}
	return Config{Host: host, Port: port}
}
