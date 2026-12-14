// Package db opens database clients from connection strings.
package db

import (
	"log"
	"strconv"
	"strings"
)

// Config is a parsed connection string.
type Config struct {
	Host string
	Port int
}

// ParseDSN parses "host:port".
func ParseDSN(dsn string) Config {
	host, portText, found := strings.Cut(dsn, ":")
	if !found {
		panic("db: dsn must look like host:port")
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		log.Fatalf("db: bad port %q", portText)
	}
	return Config{Host: host, Port: port}
}
