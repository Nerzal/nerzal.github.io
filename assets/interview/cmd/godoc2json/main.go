// godoc2json writes docs.json next to every exercise.json that lists "godoc" identifiers.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	maximumParagraphs = 2
	maximumCharacters = 600
	docIndent         = "    "
)

type docEntry struct {
	Title     string `json:"title"`
	Signature string `json:"signature"`
	Text      string `json:"text"`
	URL       string `json:"url"`
}

var (
	importPathPattern = regexp.MustCompile(`^package (\w+) // import "([^"]+)"`)
	pointerReceiver   = regexp.MustCompile(`^func \(\w* ?\*`)
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "godoc2json:", err)
		os.Exit(1)
	}
}

func run(arguments []string) error {
	folders, err := findExerciseFolders(arguments)
	if err != nil {
		return err
	}
	for _, folder := range folders {
		if err := generateForFolder(folder); err != nil {
			return fmt.Errorf("%s: %w", folder, err)
		}
	}
	return nil
}

func findExerciseFolders(arguments []string) ([]string, error) {
	if len(arguments) > 0 {
		return arguments, nil
	}
	manifests, err := filepath.Glob(filepath.Join("*", "*", "exercise.json"))
	if err != nil {
		return nil, err
	}
	folders := make([]string, 0, len(manifests))
	for _, manifest := range manifests {
		folders = append(folders, filepath.Dir(manifest))
	}
	return folders, nil
}

func generateForFolder(folder string) error {
	raw, err := os.ReadFile(filepath.Join(folder, "exercise.json"))
	if err != nil {
		return err
	}
	var manifest struct {
		Godoc []string `json:"godoc"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return err
	}
	if len(manifest.Godoc) == 0 {
		return nil
	}
	if err := rejectDuplicateKeys(manifest.Godoc); err != nil {
		return err
	}
	entries := map[string]docEntry{}
	for _, identifier := range manifest.Godoc {
		output, err := exec.Command("go", "doc", identifier).CombinedOutput()
		if err != nil {
			return fmt.Errorf("go doc %s: %w\n%s", identifier, err, output)
		}
		entry, err := parseGoDoc(identifier, string(output))
		if err != nil {
			return err
		}
		entries[lastSegment(identifier)] = entry
	}
	encoded, err := encodeDocs(entries)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(folder, "docs.json"), encoded, 0o644)
}

func lastSegment(identifier string) string {
	return identifier[strings.LastIndex(identifier, ".")+1:]
}

func rejectDuplicateKeys(identifiers []string) error {
	seen := map[string]string{}
	for _, identifier := range identifiers {
		key := lastSegment(identifier)
		if other, found := seen[key]; found {
			return fmt.Errorf("identifiers %q and %q share the docs.json key %q", other, identifier, key)
		}
		seen[key] = identifier
	}
	return nil
}

// encodeDocs relies on encoding/json sorting map keys, which keeps the output stable.
func encodeDocs(entries map[string]docEntry) ([]byte, error) {
	encoded, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(encoded, '\n'), nil
}

func parseGoDoc(identifier, output string) (docEntry, error) {
	lines := strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n")
	header := importPathPattern.FindStringSubmatch(lines[0])
	if header == nil {
		return docEntry{}, fmt.Errorf("%s: unexpected go doc header %q", identifier, lines[0])
	}
	packageName, importPath := header[1], header[2]
	signature, documentation := splitSignatureAndDocumentation(lines[1:])
	if signature == "" {
		return docEntry{}, fmt.Errorf("%s: no declaration found in go doc output", identifier)
	}
	qualifiers := strings.Split(identifier, ".")[1:]
	return docEntry{
		Title:     buildTitle(packageName, importPath, qualifiers, signature),
		Signature: signature,
		Text:      buildText(documentation),
		URL:       "https://pkg.go.dev/" + importPath + "#" + strings.Join(qualifiers, "."),
	}, nil
}

// splitSignatureAndDocumentation returns the declaration joined to one line and the unindented doc lines.
func splitSignatureAndDocumentation(lines []string) (string, []string) {
	var declaration, documentation []string
	for _, line := range lines {
		switch {
		case strings.HasPrefix(line, docIndent):
			documentation = append(documentation, strings.TrimPrefix(line, docIndent))
		case strings.TrimSpace(line) == "" && len(documentation) > 0:
			documentation = append(documentation, "")
		case strings.TrimSpace(line) != "" && len(documentation) == 0:
			declaration = append(declaration, strings.TrimSpace(line))
		}
	}
	return strings.Join(declaration, " "), documentation
}

func buildTitle(packageName, importPath string, qualifiers []string, signature string) string {
	if importPath == "builtin" {
		return qualifiers[0] + " (builtin)"
	}
	if len(qualifiers) == 2 && pointerReceiver.MatchString(signature) {
		return fmt.Sprintf("%s.(*%s).%s", packageName, qualifiers[0], qualifiers[1])
	}
	return packageName + "." + strings.Join(qualifiers, ".")
}

func buildText(documentation []string) string {
	paragraphs := groupParagraphs(documentation)
	if len(paragraphs) > maximumParagraphs {
		paragraphs = paragraphs[:maximumParagraphs]
	}
	for len(paragraphs) > 1 && joinedLength(paragraphs) > maximumCharacters {
		paragraphs = paragraphs[:len(paragraphs)-1]
	}
	text := strings.Join(paragraphs, "\n\n")
	if len(text) > maximumCharacters {
		cut := strings.LastIndex(text[:maximumCharacters], " ")
		text = strings.TrimRight(text[:cut], " ,;:") + " …"
	}
	return text
}

func joinedLength(paragraphs []string) int {
	return len(strings.Join(paragraphs, "\n\n"))
}

// groupParagraphs joins prose lines with spaces and keeps indented blocks (code, lists) line by line.
func groupParagraphs(documentation []string) []string {
	var paragraphs, current []string
	flush := func() {
		if len(current) == 0 {
			return
		}
		separator := " "
		if strings.HasPrefix(current[0], " ") || strings.HasPrefix(current[0], "\t") {
			separator = "\n"
		}
		paragraphs = append(paragraphs, strings.Join(current, separator))
		current = nil
	}
	for _, line := range documentation {
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		current = append(current, strings.TrimRight(line, " "))
	}
	flush()
	return paragraphs
}
