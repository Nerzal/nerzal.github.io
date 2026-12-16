// Package symbols exposes the standard library subset the browser runner offers to interpreted code.
package symbols

import (
	"errors"
	"fmt"
	"os"
	"reflect"
)

// After regenerating, drop the Options interface wrapper from encoding-json.go again: it refers to
// encoding/json/internal, which an outside package cannot import.
//
//go:generate go run github.com/traefik/yaegi/cmd/yaegi extract bytes container/heap container/list container/ring encoding/json errors fmt math math/bits math/rand os regexp sort strconv strings sync testing time unicode unicode/utf8

// Symbols maps "importpath/name" to the package's exported symbols.
var Symbols = map[string]map[string]reflect.Value{}

// os.Exit in exercise code must not stop the runner; it fails the current run instead.
func osExit(code int) { panic(fmt.Sprintf("os.Exit(%d) is not available here", code)) }

func osFindProcess(int) (*os.Process, error) {
	return nil, errors.New("processes are not available here")
}
