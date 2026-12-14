//go:build !windows

package retention_test

import (
	"os"
	"strconv"
	"strings"
)

// residentBytes reads the resident set size in pages from /proc/self/statm (Linux).
func residentBytes() uint64 {
	raw, err := os.ReadFile("/proc/self/statm")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(raw))
	if len(fields) < 2 {
		return 0
	}
	pages, _ := strconv.ParseUint(fields[1], 10, 64)
	return pages * uint64(os.Getpagesize())
}
