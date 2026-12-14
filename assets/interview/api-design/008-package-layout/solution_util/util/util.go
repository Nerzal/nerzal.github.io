// Package util collects helpers. Every exported name here is public API.
package util

import "strings"

type Pool struct{ Size int }

func ParseAddr(addr string) (host, port string) {
	host, port, _ = strings.Cut(addr, ":")
	return host, port
}
