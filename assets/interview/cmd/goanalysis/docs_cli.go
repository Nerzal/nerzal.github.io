//go:build !js

package main

import (
	"go/ast"
	"go/build"
	"go/doc"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"

	"nerzal.github.io/interview/internal/runnerstd"
)

// maxDocLength keeps hover texts short; the first paragraph is what a hover needs.
const maxDocLength = 600

// stdlibDocs maps "path.Name" and "path.Type.Method" to the first paragraph of their doc comment, for
// the runner's packages. cmp, slices and maps keep only the names the runner's replacements define.
func stdlibDocs() (map[string]string, error) {
	context := build.Default
	context.GOOS, context.GOARCH = "js", "wasm"
	docs := map[string]string{}
	paths := runnerPackages()
	generic := map[string]bool{}
	for _, replacement := range runnerstd.GenericPackages() {
		paths = append(paths, replacement.Path)
		generic[replacement.Path] = true
	}
	for _, path := range paths {
		pkg, err := context.Import(path, "", 0)
		if err != nil {
			return nil, err
		}
		fileSet := token.NewFileSet()
		var files []*ast.File
		for _, name := range pkg.GoFiles {
			file, err := parser.ParseFile(fileSet, filepath.Join(pkg.Dir, name), nil, parser.ParseComments)
			if err != nil {
				return nil, err
			}
			files = append(files, file)
		}
		documentation, err := doc.NewFromFiles(fileSet, files, path)
		if err != nil {
			return nil, err
		}
		add := func(key, text string) {
			if text = firstParagraph(text); text != "" {
				docs[path+"."+key] = text
			}
		}
		for _, function := range documentation.Funcs {
			add(function.Name, function.Doc)
		}
		for _, typ := range documentation.Types {
			add(typ.Name, typ.Doc)
			for _, function := range typ.Funcs {
				add(function.Name, function.Doc)
			}
			for _, method := range typ.Methods {
				add(typ.Name+"."+method.Name, method.Doc)
			}
			addValues(typ.Consts, add)
			addValues(typ.Vars, add)
		}
		addValues(documentation.Consts, add)
		addValues(documentation.Vars, add)
		if generic[path] {
			keepRunnerNames(docs, path)
		}
	}
	return docs, nil
}

func addValues(values []*doc.Value, add func(key, text string)) {
	for _, value := range values {
		for _, name := range value.Names {
			add(name, value.Doc)
		}
	}
}

// keepRunnerNames drops docs for generic functions the runner's replacement does not define.
func keepRunnerNames(docs map[string]string, path string) {
	var source string
	for _, replacement := range runnerstd.GenericPackages() {
		if replacement.Path == path {
			source = replacement.Source
		}
	}
	for key := range docs {
		name, found := strings.CutPrefix(key, path+".")
		if found && !strings.Contains(source, "func "+name+"[") && !strings.Contains(source, "type "+name+" ") {
			delete(docs, key)
		}
	}
}

func firstParagraph(text string) string {
	paragraph, _, _ := strings.Cut(strings.TrimSpace(text), "\n\n")
	paragraph = strings.Join(strings.Fields(paragraph), " ")
	if len(paragraph) > maxDocLength {
		paragraph = paragraph[:strings.LastIndex(paragraph[:maxDocLength], " ")] + " …"
	}
	return paragraph
}
