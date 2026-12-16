// Package runnerstd holds the Go sources the browser runner and the editor's analysis service use in
// place of the standard library's generic packages: Yaegi cannot infer type parameters from ~[]E, so
// cmp, slices and maps are simplified re-implementations, and Yaegi lacks the min and max builtins.
package runnerstd

import _ "embed"

//go:embed cmp.go.txt
var cmpSource string

//go:embed slices.go.txt
var slicesSource string

//go:embed maps.go.txt
var mapsSource string

// Builtins defines min and max for package practice; the runner adds it unless the code has its own.
//
//go:embed builtins.go.txt
var Builtins string

// GenericPackage is one replacement package, by import path.
type GenericPackage struct {
	Path   string
	Source string
}

// GenericPackages lists the replacements in dependency order (slices imports cmp).
func GenericPackages() []GenericPackage {
	return []GenericPackage{{"cmp", cmpSource}, {"slices", slicesSource}, {"maps", mapsSource}}
}
