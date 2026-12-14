package retention_test

import (
	"syscall"
	"unsafe"
)

type processMemoryCounters struct {
	size                       uint32
	pageFaultCount             uint32
	peakWorkingSetSize         uintptr
	workingSetSize             uintptr
	quotaPeakPagedPoolUsage    uintptr
	quotaPagedPoolUsage        uintptr
	quotaPeakNonPagedPoolUsage uintptr
	quotaNonPagedPoolUsage     uintptr
	pagefileUsage              uintptr
	peakPagefileUsage          uintptr
}

var getProcessMemoryInfo = syscall.NewLazyDLL("kernel32.dll").NewProc("K32GetProcessMemoryInfo")

// residentBytes is the working set of this process, the Windows counterpart of RSS.
func residentBytes() uint64 {
	counters := processMemoryCounters{size: uint32(unsafe.Sizeof(processMemoryCounters{}))}
	process, _ := syscall.GetCurrentProcess()
	getProcessMemoryInfo.Call(uintptr(process), uintptr(unsafe.Pointer(&counters)), uintptr(counters.size))
	return uint64(counters.workingSetSize)
}
