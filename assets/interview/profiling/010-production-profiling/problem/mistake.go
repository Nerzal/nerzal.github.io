package problem

import (
	"net/http"
	_ "net/http/pprof" // registers /debug/pprof/ on http.DefaultServeMux as a side effect
)

// NewMistakenHandler is what http.ListenAndServe(addr, nil) serves: the DefaultServeMux, including everything that imports registered on it.
func NewMistakenHandler() http.Handler {
	return http.DefaultServeMux
}
