package schedulerlatency_test

import (
	"syscall"
	"unsafe"
)

// time.Now has a resolution of about 0.5 ms on Windows, too coarse for request latencies of 100 microseconds.
var (
	queryCounter   = syscall.NewLazyDLL("kernel32.dll").NewProc("QueryPerformanceCounter")
	queryFrequency = syscall.NewLazyDLL("kernel32.dll").NewProc("QueryPerformanceFrequency")
	frequency      = func() int64 { var value int64; queryFrequency.Call(uintptr(unsafe.Pointer(&value))); return value }()
)

func preciseNanoseconds() int64 {
	var ticks int64
	queryCounter.Call(uintptr(unsafe.Pointer(&ticks)))
	return ticks * 1_000_000_000 / frequency
}
