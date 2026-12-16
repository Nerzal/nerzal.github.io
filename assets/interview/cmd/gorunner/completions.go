package main

import (
	"go/constant"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"nerzal.github.io/interview/internal/runnerstd"
)

// Completion is one package member the editor offers after "package.".
type Completion struct {
	Label  string `json:"label"`
	Type   string `json:"type"`
	Detail string `json:"detail,omitempty"`
}

var genericFunc = regexp.MustCompile(`(?m)^func (\w+)(\[[^\]]*\])?(\([^)]*\)[^{]*)\{`)

// completions lists what interpreted code can use from each package, so the editor only suggests what runs.
func completions() map[string][]Completion {
	byPackage := map[string][]Completion{}
	for key, members := range runnerSymbols() {
		path := key[:strings.LastIndex(key, "/")]
		path = strings.TrimSuffix(path, "/.")
		for name, value := range members {
			if strings.HasPrefix(name, "_") {
				continue
			}
			byPackage[path] = append(byPackage[path], completionFor(name, value))
		}
	}
	for _, generic := range runnerstd.GenericPackages() {
		path := generic.Path
		for _, match := range genericFunc.FindAllStringSubmatch(generic.Source, -1) {
			byPackage[path] = append(byPackage[path], Completion{Label: match[1], Type: "function", Detail: "func" + match[2] + strings.TrimSpace(match[3])})
		}
		if path == "cmp" {
			byPackage[path] = append(byPackage[path], Completion{Label: "Ordered", Type: "type"})
		}
	}
	for path := range byPackage {
		slices.SortFunc(byPackage[path], func(a, b Completion) int { return strings.Compare(a.Label, b.Label) })
	}
	return byPackage
}

func completionFor(name string, value reflect.Value) Completion {
	if _, isConstant := value.Interface().(constant.Value); isConstant {
		return Completion{Label: name, Type: "constant"}
	}
	switch {
	case value.Kind() == reflect.Func:
		return Completion{Label: name, Type: "function", Detail: strings.ReplaceAll(value.Type().String(), "interface {}", "any")}
	case value.Kind() == reflect.Pointer && value.IsNil():
		return Completion{Label: name, Type: "type"}
	case value.Kind() == reflect.Pointer:
		return Completion{Label: name, Type: "variable", Detail: value.Type().Elem().String()}
	default:
		return Completion{Label: name, Type: "constant", Detail: value.Type().String()}
	}
}
