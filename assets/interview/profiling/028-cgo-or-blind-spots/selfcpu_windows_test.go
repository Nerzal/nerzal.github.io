package blindspots_test

import "syscall"

// selfCPUMilliseconds is the user plus kernel time this process has consumed according to the operating system (resolution about 16 ms on Windows).
func selfCPUMilliseconds() float64 {
	var creation, exit, kernel, user syscall.Filetime
	handle, _ := syscall.GetCurrentProcess()
	syscall.GetProcessTimes(handle, &creation, &exit, &kernel, &user)
	ticks := func(value syscall.Filetime) uint64 { return uint64(value.HighDateTime)<<32 | uint64(value.LowDateTime) }
	return float64(ticks(kernel)+ticks(user)) / 10000
}
