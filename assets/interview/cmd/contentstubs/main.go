// Command contentstubs writes the Hugo content page (EN and DE) for every exercise.
// Run from assets/interview: go run ./cmd/contentstubs -content ../../content
// Pages only carry front matter; title, description and level come from exercise.json,
// so the exercise folder stays the single source of truth.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

type localized struct {
	En string `json:"en"`
	De string `json:"de"`
}

type exercise struct {
	ID          string    `json:"id"`
	Track       string    `json:"track"`
	Order       int       `json:"order"`
	Level       string    `json:"level"`
	Title       localized `json:"title"`
	Description localized `json:"description"`
}

func main() {
	contentRoot := flag.String("content", "../../content", "Hugo content directory that holds en/ and de/")
	flag.Parse()
	if err := run(*contentRoot); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(contentRoot string) error {
	paths, err := filepath.Glob(filepath.Join("*", "*", "exercise.json"))
	if err != nil {
		return err
	}
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var content exercise
		if err := json.Unmarshal(raw, &content); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		folder := filepath.ToSlash(filepath.Join(content.Track, filepath.Base(filepath.Dir(path))))
		for language, page := range pages(content, folder) {
			target := filepath.Join(contentRoot, language, "interview", content.Track, content.ID+".md")
			if err := os.WriteFile(target, []byte(page), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

func pages(content exercise, folder string) map[string]string {
	return map[string]string{
		"en": frontMatter(content.Title.En, content.Description.En, folder, content.Level, content.Order),
		"de": frontMatter(content.Title.De, content.Description.De, folder, content.Level, content.Order),
	}
}

func frontMatter(title, description, folder, level string, order int) string {
	return "---\n" +
		"title: " + strconv.Quote(title) + "\n" +
		"description: " + strconv.Quote(description) + "\n" +
		"exercise: " + strconv.Quote(folder) + "\n" +
		"level: " + strconv.Quote(level) + "\n" +
		"weight: " + strconv.Itoa(order) + "\n" +
		"---\n"
}
