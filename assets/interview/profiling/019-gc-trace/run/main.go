// Command run answers a fixed number of requests; start it with GODEBUG=gctrace=1 to see the garbage collector at work.
package main

import (
	"flag"
	"fmt"
	"os"

	"nerzal.github.io/interview/profiling/019-gc-trace/problem"
)

func main() {
	mode := flag.String("mode", "alloc", "alloc: new buffer per request, reuse: one buffer for all requests")
	requests := flag.Int("requests", 2000, "number of requests to answer")
	flag.Parse()

	cache := problem.NewCache()
	buffer := problem.NewResponseBuffer()
	total := 0
	for request := range *requests {
		switch *mode {
		case "alloc":
			total += cache.RespondAllocating(request)
		case "reuse":
			total += cache.RespondReusing(buffer, request)
		default:
			fmt.Fprintln(os.Stderr, "unknown mode", *mode)
			os.Exit(2)
		}
	}
	fmt.Println("checksum", total)
}
