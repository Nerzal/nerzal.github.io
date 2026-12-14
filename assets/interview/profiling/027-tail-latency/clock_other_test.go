//go:build !windows

package taillatency_test

import "time"

var origin = time.Now()

func preciseNanoseconds() int64 { return int64(time.Since(origin)) }
