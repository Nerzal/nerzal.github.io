// Command goanalysis is the live-coding editor's language service: completion, diagnostics and hover
// for package practice, computed with go/types (the type checker gopls uses). gopls itself cannot run in
// a browser because it loads packages through the go command.
//
// Built for js/wasm it runs in a web worker (main_js.go). The standard library it knows comes from a
// bundle of js/wasm export data for exactly the packages the runner offers (main_cli.go -bundle), plus
// the runner's own cmp, slices and maps (internal/runnerstd), so it suggests only what the runner can run.
//
//	GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o ../../static/interview/go/analysis.wasm ./cmd/goanalysis
//	go run ./cmd/goanalysis -bundle ../../static/interview/go/stdlib.bundle
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/gcexportdata"

	"nerzal.github.io/interview/internal/runnerstd"
)

const (
	practicePath = "exercise/practice"
	practiceFile = "practice.go"
	testFile     = "practice_test.go"
)

// Service type-checks practice.go together with the exercise's fixed test file.
type Service struct {
	fileSet    *token.FileSet
	exportData map[string][]byte
	packages   map[string]*types.Package
	testSource string
	// docs maps "path.Name" and "path.Type.Method" to doc text (goanalysis -docs).
	docs map[string]string
}

// Completion is one suggestion; Type is a CodeMirror completion type. Edit, when set, is applied
// together with the completion (the import a package member needs).
type Completion struct {
	Label  string    `json:"label"`
	Type   string    `json:"type"`
	Detail string    `json:"detail,omitempty"`
	Edit   *TextEdit `json:"edit,omitempty"`
}

// TextEdit replaces From to To (UTF-16 offsets into practice.go) with Insert.
type TextEdit struct {
	From   int    `json:"from"`
	To     int    `json:"to"`
	Insert string `json:"insert"`
}

// CompletionResult replaces the source from From (a UTF-16 offset) up to the cursor.
type CompletionResult struct {
	From    int          `json:"from"`
	Options []Completion `json:"options"`
}

// Diagnostic spans From to To, both UTF-16 offsets into practice.go.
type Diagnostic struct {
	From     int    `json:"from"`
	To       int    `json:"to"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

// Hover describes the identifier between From and To.
type Hover struct {
	From int    `json:"from"`
	To   int    `json:"to"`
	Text string `json:"text"`
	Doc  string `json:"doc,omitempty"`
}

// Signature is the call around the cursor. Parameters holds [from, to) of each parameter in Label;
// Active is the parameter being typed, or -1.
type Signature struct {
	Label      string   `json:"label"`
	Parameters [][2]int `json:"parameters"`
	Active     int      `json:"active"`
	Doc        string   `json:"doc,omitempty"`
}

// NewService prepares the importer; the runner's generic packages are type-checked from source up front.
func NewService(exportData map[string][]byte) (*Service, error) {
	service := &Service{fileSet: token.NewFileSet(), exportData: exportData, packages: map[string]*types.Package{}}
	for _, generic := range runnerstd.GenericPackages() {
		file, err := parser.ParseFile(service.fileSet, generic.Path+".go", generic.Source, 0)
		if err != nil {
			return nil, err
		}
		checked, err := (&types.Config{Importer: service}).Check(generic.Path, service.fileSet, []*ast.File{file}, nil)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", generic.Path, err)
		}
		service.packages[generic.Path] = checked
	}
	return service, nil
}

// Span is [From, To) in UTF-16 offsets.
type Span struct {
	From int `json:"from"`
	To   int `json:"to"`
}

// References lists every use of the name under the cursor in practice.go. Renamable is false when
// renaming would break the code; Reason is "tests" (the tests use the name) or "outside" (not declared in
// practice.go). The editor words it in the page's language.
type References struct {
	Spans      []Span `json:"spans"`
	Definition *Span  `json:"definition,omitempty"`
	Renamable  bool   `json:"renamable"`
	Reason     string `json:"reason,omitempty"`
}

// References resolves the identifier at cursor (a UTF-16 offset) to its object and collects its uses.
func (service *Service) References(source string, cursor int) *References {
	result := service.check([]byte(source))
	position := result.tokenFile.Pos(byteOffset(result.source, cursor))
	var target types.Object
	ast.Inspect(result.file, func(node ast.Node) bool {
		if identifier, ok := node.(*ast.Ident); ok && identifier.Pos() <= position && position <= identifier.End() {
			if target = result.info.Uses[identifier]; target == nil {
				target = result.info.Defs[identifier]
			}
		}
		return target == nil
	})
	if target == nil {
		return nil
	}
	if _, isPackage := target.(*types.PkgName); isPackage {
		return nil
	}
	references := &References{Renamable: true}
	span := func(identifier *ast.Ident) Span {
		start := result.tokenFile.Offset(identifier.Pos())
		return Span{From: utf16Offset(result.source, start), To: utf16Offset(result.source, start+len(identifier.Name))}
	}
	usedByTests := false
	collect := func(uses map[*ast.Ident]types.Object) {
		for identifier, object := range uses {
			if object != target {
				continue
			}
			if !result.inPractice(identifier.Pos()) {
				usedByTests = true
				continue
			}
			found := span(identifier)
			references.Spans = append(references.Spans, found)
			if identifier.Pos() == target.Pos() {
				references.Definition = &found
			}
		}
	}
	collect(result.info.Defs)
	collect(result.info.Uses)
	slices.SortFunc(references.Spans, func(a, b Span) int { return a.From - b.From })
	switch {
	case target.Pkg() != result.pkg || !result.inPractice(target.Pos()):
		references.Renamable, references.Reason = false, "outside"
	case usedByTests:
		references.Renamable, references.Reason = false, "tests"
	}
	return references
}

// SetDocs sets the standard library doc index.
func (service *Service) SetDocs(docs map[string]string) {
	service.docs = docs
}

// SetTest sets the exercise's test file, which is checked with every request.
func (service *Service) SetTest(source string) {
	service.testSource = source
}

// Import implements types.Importer from the export data bundle. Anything else is not in the runner.
func (service *Service) Import(path string) (*types.Package, error) {
	if known, ok := service.packages[path]; ok && known.Complete() {
		return known, nil
	}
	data, ok := service.exportData[path]
	if !ok {
		return nil, fmt.Errorf("package %s is not available in the browser runner", path)
	}
	return gcexportdata.Read(bytes.NewReader(data), service.fileSet, service.packages, path)
}

// inPractice reports whether position lies in practice.go; the test file shares the package scope.
func (result *checked) inPractice(position token.Pos) bool {
	base := result.tokenFile.Base()
	return int(position) >= base && int(position) <= base+result.tokenFile.Size()
}

// checked is one type-checked version of practice.go.
type checked struct {
	file      *ast.File
	tokenFile *token.File
	source    []byte
	info      *types.Info
	pkg       *types.Package
	parseErrs scanner.ErrorList
	typeErrs  []types.Error
	// testErrors are already formatted: the test file leaves the file set before they are reported.
	testErrors []string
}

func (service *Service) check(source []byte) *checked {
	result := &checked{source: source, info: &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}}
	file, err := parser.ParseFile(service.fileSet, practiceFile, source, parser.AllErrors|parser.SkipObjectResolution|parser.ParseComments)
	if list, ok := err.(scanner.ErrorList); ok {
		result.parseErrs = list
	}
	result.file = file
	result.tokenFile = service.fileSet.File(file.Pos())
	files := []*ast.File{file}
	var testTokenFile *token.File
	if service.testSource != "" {
		if test, err := parser.ParseFile(service.fileSet, testFile, service.testSource, parser.SkipObjectResolution); err == nil {
			files = append(files, test)
			testTokenFile = service.fileSet.File(test.Pos())
		}
	}
	config := &types.Config{Importer: service, Error: func(err error) {
		typeError, ok := err.(types.Error)
		if !ok {
			return
		}
		if service.fileSet.File(typeError.Pos) == result.tokenFile {
			result.typeErrs = append(result.typeErrs, typeError)
		} else {
			line := service.fileSet.Position(typeError.Pos).Line
			result.testErrors = append(result.testErrors,
				fmt.Sprintf("%s:%d: %s (the tests expect a different declaration)", testFile, line, typeError.Msg))
		}
	}}
	result.pkg, _ = config.Check(practicePath, service.fileSet, files, result.info)
	// Every request parses fresh files; dropping them keeps the file set from growing while the learner types.
	service.fileSet.RemoveFile(result.tokenFile)
	if testTokenFile != nil {
		service.fileSet.RemoveFile(testTokenFile)
	}
	return result
}

// Diagnose reports syntax errors, or type errors when the file parses. Errors the learner's code causes in
// the fixed test file (usually a changed signature) are shown on the first line.
func (service *Service) Diagnose(source string) []Diagnostic {
	result := service.check([]byte(source))
	diagnostics := []Diagnostic{}
	if len(result.parseErrs) > 0 {
		for _, parseError := range result.parseErrs {
			diagnostics = append(diagnostics, diagnosticAt(result.source, parseError.Pos.Offset, parseError.Msg))
		}
		return diagnostics
	}
	for _, typeError := range result.typeErrs {
		diagnostics = append(diagnostics, diagnosticAt(result.source, result.tokenFile.Offset(typeError.Pos), typeError.Msg))
	}
	for _, message := range result.testErrors {
		diagnostics = append(diagnostics, diagnosticAt(result.source, 0, message))
	}
	return diagnostics
}

func diagnosticAt(source []byte, offset int, message string) Diagnostic {
	offset = min(max(offset, 0), len(source))
	end := offset
	for end < len(source) && isWordByte(source[end]) {
		end++
	}
	if end == offset && end < len(source) && source[end] != '\n' {
		end++
	}
	return Diagnostic{From: utf16Offset(source, offset), To: utf16Offset(source, end), Severity: "error", Message: message}
}

// Complete suggests members after "x." and names in scope otherwise. cursor is a UTF-16 offset.
func (service *Service) Complete(source string, cursor int) CompletionResult {
	original := []byte(source)
	offset := byteOffset(original, cursor)
	start := offset
	for start > 0 && isWordByte(original[start-1]) {
		start--
	}
	patched := original
	afterDot := start > 0 && original[start-1] == '.'
	if afterDot && start == offset {
		// A dangling "x." does not parse as a selector; a placeholder name makes it one.
		patched = slices.Concat(original[:offset], []byte("_"), original[offset:])
	}
	result := service.check(patched)
	from := utf16Offset(original, start)
	position := result.tokenFile.Pos(offset)
	if afterDot {
		if selector := selectorAt(result.file, position); selector != nil {
			return CompletionResult{From: from, Options: service.members(result, selector.X)}
		}
		return CompletionResult{From: from, Options: nil}
	}
	names := scopeNames(result, position)
	return CompletionResult{From: from, Options: append(names, service.unimportedPackages(result, names)...)}
}

func selectorAt(file *ast.File, position token.Pos) *ast.SelectorExpr {
	var found *ast.SelectorExpr
	ast.Inspect(file, func(node ast.Node) bool {
		if selector, ok := node.(*ast.SelectorExpr); ok && selector.Sel.Pos() <= position && position <= selector.Sel.End() {
			found = selector
		}
		return found == nil
	})
	return found
}

// members lists a package's exported names, or the fields and methods of an expression's type.
func (service *Service) members(result *checked, expression ast.Expr) []Completion {
	qualifier := qualifierFor(result.pkg)
	if identifier, ok := expression.(*ast.Ident); ok {
		if pkgName, ok := result.info.Uses[identifier].(*types.PkgName); ok {
			return packageMembers(pkgName.Imported(), qualifier)
		}
		if result.info.Uses[identifier] == nil {
			// Not imported yet: offer the runner package of that name and add its import on acceptance.
			if path, found := service.pathForName(identifier.Name); found {
				if imported, err := service.Import(path); err == nil {
					options := packageMembers(imported, qualifier)
					edit := importEdit(result, path)
					for index := range options {
						options[index].Edit = edit
					}
					return options
				}
			}
		}
	}
	typeAndValue, ok := result.info.Types[expression]
	if !ok || typeAndValue.Type == nil {
		return nil
	}
	return typeMembers(typeAndValue.Type, result.pkg, qualifier)
}

// pathForName finds the runner package whose last path element is name ("heap" -> "container/heap").
func (service *Service) pathForName(name string) (string, bool) {
	for path := range service.availablePaths() {
		if path == name || strings.HasSuffix(path, "/"+name) {
			return path, true
		}
	}
	return "", false
}

// importEdit adds path to the import block, or as its own import declaration after the last one or the
// package clause. Formatting afterwards keeps it as is.
func importEdit(result *checked, path string) *TextEdit {
	at := func(position token.Pos) int { return utf16Offset(result.source, result.tokenFile.Offset(position)) }
	var last *ast.GenDecl
	for _, declaration := range result.file.Decls {
		if general, ok := declaration.(*ast.GenDecl); ok && general.Tok == token.IMPORT {
			last = general
		}
	}
	switch {
	case last != nil && last.Rparen.IsValid():
		offset := at(last.Rparen)
		return &TextEdit{From: offset, To: offset, Insert: "\t" + strconv.Quote(path) + "\n"}
	case last != nil:
		offset := at(last.End())
		return &TextEdit{From: offset, To: offset, Insert: "\nimport " + strconv.Quote(path)}
	default:
		offset := at(result.file.Name.End())
		return &TextEdit{From: offset, To: offset, Insert: "\n\nimport " + strconv.Quote(path)}
	}
}

func (service *Service) availablePaths() map[string]bool {
	paths := map[string]bool{}
	for path := range service.exportData {
		paths[path] = true
	}
	for _, generic := range runnerstd.GenericPackages() {
		paths[generic.Path] = true
	}
	return paths
}

func packageMembers(pkg *types.Package, qualifier types.Qualifier) []Completion {
	var options []Completion
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		if object := scope.Lookup(name); object.Exported() {
			options = append(options, completionFor(object, qualifier))
		}
	}
	return options
}

// typeMembers lists fields (including promoted ones) and methods. Pointer-receiver methods are offered on
// values too, as Go allows them on addressable values.
func typeMembers(typ types.Type, current *types.Package, qualifier types.Qualifier) []Completion {
	visible := func(object types.Object) bool { return object.Exported() || object.Pkg() == current }
	seen := map[string]bool{}
	var options []Completion
	add := func(object types.Object) {
		if !seen[object.Name()] && visible(object) {
			seen[object.Name()] = true
			options = append(options, completionFor(object, qualifier))
		}
	}
	addFields(typ, add, 0)
	methodSets := []*types.MethodSet{types.NewMethodSet(typ)}
	if _, isPointer := typ.Underlying().(*types.Pointer); !isPointer && !types.IsInterface(typ) {
		methodSets = append(methodSets, types.NewMethodSet(types.NewPointer(typ)))
	}
	for _, methodSet := range methodSets {
		for selection := range methodSet.Methods() {
			add(selection.Obj())
		}
	}
	return options
}

func addFields(typ types.Type, add func(types.Object), depth int) {
	if pointer, ok := typ.Underlying().(*types.Pointer); ok {
		typ = pointer.Elem()
	}
	structType, ok := typ.Underlying().(*types.Struct)
	if !ok || depth > 3 {
		return
	}
	for field := range structType.Fields() {
		add(field)
	}
	for field := range structType.Fields() {
		if field.Embedded() {
			addFields(field.Type(), add, depth+1)
		}
	}
}

// scopeNames lists what is visible at position, innermost first; locals only once declared.
func scopeNames(result *checked, position token.Pos) []Completion {
	if result.pkg == nil {
		return nil
	}
	qualifier := qualifierFor(result.pkg)
	seen := map[string]bool{}
	var options []Completion
	scope := result.pkg.Scope().Innermost(position)
	if scope == nil {
		scope = result.pkg.Scope()
	}
	for ; scope != nil; scope = scope.Parent() {
		local := scope != result.pkg.Scope() && scope != types.Universe && scope.Parent() != types.Universe
		for _, name := range scope.Names() {
			object := scope.Lookup(name)
			if seen[name] || name == "_" || (local && object.Pos() > position) {
				continue
			}
			if object.Pkg() == result.pkg && object.Pos().IsValid() && !result.inPractice(object.Pos()) {
				continue // declared in the test file
			}
			seen[name] = true
			options = append(options, completionFor(object, qualifier))
		}
	}
	return options
}

// unimportedPackages offers runner packages the file does not import yet, each with its import.
func (service *Service) unimportedPackages(result *checked, known []Completion) []Completion {
	seen := map[string]bool{}
	for _, option := range known {
		seen[option.Label] = true
	}
	var options []Completion
	for path := range service.availablePaths() {
		name := path[strings.LastIndex(path, "/")+1:]
		if !seen[name] {
			seen[name] = true
			options = append(options, Completion{Label: name, Type: "namespace", Detail: path, Edit: importEdit(result, path)})
		}
	}
	slices.SortFunc(options, func(a, b Completion) int { return strings.Compare(a.Label, b.Label) })
	return options
}

// Format is gofmt; nil when the file does not parse.
func (service *Service) Format(source string) *string {
	formatted, err := format.Source([]byte(source))
	if err != nil {
		return nil
	}
	text := string(formatted)
	return &text
}

func qualifierFor(current *types.Package) types.Qualifier {
	return func(pkg *types.Package) string {
		if pkg == current {
			return ""
		}
		return pkg.Name()
	}
}

func completionFor(object types.Object, qualifier types.Qualifier) Completion {
	switch object := object.(type) {
	case *types.Func:
		signature := object.Signature()
		kind := "function"
		if signature.Recv() != nil {
			kind = "method"
		}
		return Completion{Label: object.Name(), Type: kind, Detail: strings.TrimPrefix(types.TypeString(signature, qualifier), "func")}
	case *types.Var:
		kind := "variable"
		if object.IsField() {
			kind = "property"
		}
		return Completion{Label: object.Name(), Type: kind, Detail: types.TypeString(object.Type(), qualifier)}
	case *types.Const:
		return Completion{Label: object.Name(), Type: "constant", Detail: types.TypeString(object.Type(), qualifier)}
	case *types.TypeName:
		kind := "type"
		switch object.Type().Underlying().(type) {
		case *types.Struct:
			kind = "class"
		case *types.Interface:
			kind = "interface"
		}
		return Completion{Label: object.Name(), Type: kind}
	case *types.PkgName:
		return Completion{Label: object.Name(), Type: "namespace", Detail: object.Imported().Path()}
	case *types.Builtin:
		return Completion{Label: object.Name(), Type: "function", Detail: "builtin"}
	default:
		return Completion{Label: object.Name(), Type: "constant"}
	}
}

// Hover returns the declaration of the identifier at cursor (a UTF-16 offset), or nil.
func (service *Service) Hover(source string, cursor int) *Hover {
	result := service.check([]byte(source))
	position := result.tokenFile.Pos(byteOffset(result.source, cursor))
	var identifier *ast.Ident
	ast.Inspect(result.file, func(node ast.Node) bool {
		if candidate, ok := node.(*ast.Ident); ok && candidate.Pos() <= position && position < candidate.End() {
			identifier = candidate
		}
		return identifier == nil
	})
	if identifier == nil {
		return nil
	}
	object := result.info.Uses[identifier]
	if object == nil {
		object = result.info.Defs[identifier]
	}
	if object == nil {
		return nil
	}
	start := result.tokenFile.Offset(identifier.Pos())
	return &Hover{
		From: utf16Offset(result.source, start),
		To:   utf16Offset(result.source, start+len(identifier.Name)),
		Text: types.ObjectString(object, qualifierFor(result.pkg)),
		Doc:  service.docFor(result, object),
	}
}

// docFor is the doc comment of a declaration in practice.go, or the standard library's from the index.
func (service *Service) docFor(result *checked, object types.Object) string {
	if object.Pkg() == nil {
		return ""
	}
	if object.Pkg() == result.pkg {
		if result.inPractice(object.Pos()) {
			return firstParagraphOf(declarationDoc(result.file, object.Pos()))
		}
		return ""
	}
	key := object.Pkg().Path() + "." + object.Name()
	if function, ok := object.(*types.Func); ok && function.Signature().Recv() != nil {
		receiver := function.Signature().Recv().Type()
		if pointer, ok := receiver.(*types.Pointer); ok {
			receiver = pointer.Elem()
		}
		if named, ok := receiver.(*types.Named); ok {
			key = object.Pkg().Path() + "." + named.Obj().Name() + "." + object.Name()
		}
	}
	return service.docs[key]
}

// declarationDoc finds the comment of whatever declares the name at position.
func declarationDoc(file *ast.File, position token.Pos) string {
	var found *ast.CommentGroup
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncDecl:
			if node.Name.Pos() == position {
				found = node.Doc
			}
		case *ast.GenDecl:
			for _, spec := range node.Specs {
				var names []*ast.Ident
				var doc *ast.CommentGroup
				switch spec := spec.(type) {
				case *ast.TypeSpec:
					names, doc = []*ast.Ident{spec.Name}, spec.Doc
				case *ast.ValueSpec:
					names, doc = spec.Names, spec.Doc
				}
				for _, name := range names {
					if name.Pos() == position {
						found = doc
						if found == nil {
							found = node.Doc
						}
					}
				}
			}
		case *ast.Field:
			for _, name := range node.Names {
				if name.Pos() == position {
					found = node.Doc
					if found == nil {
						found = node.Comment
					}
				}
			}
		}
		return found == nil
	})
	return found.Text()
}

func firstParagraphOf(text string) string {
	paragraph, _, _ := strings.Cut(strings.TrimSpace(text), "\n\n")
	return strings.Join(strings.Fields(paragraph), " ")
}

// Signature finds the call whose argument list holds the cursor. Unfinished calls ("f(a, ") are closed
// with ")" for the type check; the argument index comes from the tokens, so commas in strings do not count.
func (service *Service) Signature(source string, cursor int) *Signature {
	original := []byte(source)
	offset := byteOffset(original, cursor)
	paren, active, ok := openCall(original[:offset])
	if !ok {
		return nil
	}
	result := service.check(original)
	call := callAt(result, paren)
	if call == nil {
		result = service.check(slices.Concat(original[:offset], []byte(")"), original[offset:]))
		call = callAt(result, paren)
	}
	if call == nil {
		return nil
	}
	typeAndValue := result.info.Types[call.Fun]
	signature, isSignature := typeAndValue.Type.(*types.Signature)
	if !isSignature || typeAndValue.IsType() || typeAndValue.IsBuiltin() {
		return nil
	}
	return service.describeCall(result, call, signature, active)
}

// openCall scans the tokens before the cursor for the innermost unclosed "(" and counts its commas.
func openCall(before []byte) (paren int, commas int, ok bool) {
	type open struct {
		token  token.Token
		offset int
		commas int
	}
	var stack []open
	var scan scanner.Scanner
	fileSet := token.NewFileSet()
	file := fileSet.AddFile("", -1, len(before))
	scan.Init(file, before, nil, 0)
	for {
		position, tok, _ := scan.Scan()
		switch tok {
		case token.EOF:
			if len(stack) == 0 || stack[len(stack)-1].token != token.LPAREN {
				return 0, 0, false
			}
			top := stack[len(stack)-1]
			return top.offset, top.commas, true
		case token.LPAREN, token.LBRACK, token.LBRACE:
			stack = append(stack, open{token: tok, offset: file.Offset(position)})
		case token.RPAREN, token.RBRACK, token.RBRACE:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case token.COMMA:
			if len(stack) > 0 {
				stack[len(stack)-1].commas++
			}
		}
	}
}

func callAt(result *checked, parenOffset int) *ast.CallExpr {
	var found *ast.CallExpr
	ast.Inspect(result.file, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok && result.tokenFile.Offset(call.Lparen) == parenOffset {
			found = call
		}
		return found == nil
	})
	return found
}

func (service *Service) describeCall(result *checked, call *ast.CallExpr, signature *types.Signature, active int) *Signature {
	qualifier := qualifierFor(result.pkg)
	name := "func"
	var object types.Object
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		name, object = fun.Name, result.info.Uses[fun]
	case *ast.SelectorExpr:
		name, object = fun.Sel.Name, result.info.Uses[fun.Sel]
	}
	var label strings.Builder
	label.WriteString(name + "(")
	params := signature.Params()
	ranges := make([][2]int, 0, params.Len())
	for index := range params.Len() {
		if index > 0 {
			label.WriteString(", ")
		}
		start := label.Len()
		param := params.At(index)
		if param.Name() != "" {
			label.WriteString(param.Name() + " ")
		}
		if signature.Variadic() && index == params.Len()-1 {
			label.WriteString("..." + types.TypeString(param.Type().(*types.Slice).Elem(), qualifier))
		} else {
			label.WriteString(types.TypeString(param.Type(), qualifier))
		}
		ranges = append(ranges, [2]int{start, label.Len()})
	}
	label.WriteString(")")
	if results := signature.Results(); results.Len() > 0 {
		resultTypes := types.TypeString(results, qualifier)
		if results.Len() == 1 && results.At(0).Name() == "" {
			resultTypes = strings.Trim(resultTypes, "()")
		}
		label.WriteString(" " + resultTypes)
	}
	switch {
	case signature.Variadic() && active >= params.Len()-1:
		active = params.Len() - 1
	case active >= params.Len():
		active = -1
	}
	described := &Signature{Label: label.String(), Parameters: ranges, Active: active}
	if object != nil {
		described.Doc = service.docFor(result, object)
	}
	return described
}

func isWordByte(character byte) bool {
	return character == '_' || character >= '0' && character <= '9' || character >= 'a' && character <= 'z' ||
		character >= 'A' && character <= 'Z' || character >= 0x80
}
