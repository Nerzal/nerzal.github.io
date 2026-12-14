package main

import (
	"strings"
	"testing"
)

func TestParseGoDoc(t *testing.T) {
	cases := []struct {
		name, identifier, output string
		title, signature, url    string
		textPrefix               string
	}{
		{
			name: "function", identifier: "regexp.MustCompile",
			output:    "package regexp // import \"regexp\"\n\nfunc MustCompile(str string) *Regexp\n    MustCompile is like Compile\n    but panics.\n",
			title:     "regexp.MustCompile",
			signature: "func MustCompile(str string) *Regexp",
			url:       "https://pkg.go.dev/regexp#MustCompile", textPrefix: "MustCompile is like Compile but panics.",
		},
		{
			name: "pointer method", identifier: "regexp.Regexp.MatchString",
			output:    "package regexp // import \"regexp\"\n\nfunc (re *Regexp) MatchString(s string) bool\n    MatchString reports.\n",
			title:     "regexp.(*Regexp).MatchString",
			signature: "func (re *Regexp) MatchString(s string) bool",
			url:       "https://pkg.go.dev/regexp#Regexp.MatchString", textPrefix: "MatchString reports.",
		},
		{
			name: "value method", identifier: "time.Time.Unix",
			output:    "package time // import \"time\"\n\nfunc (t Time) Unix() int64\n    Unix returns.\n",
			title:     "time.Time.Unix",
			signature: "func (t Time) Unix() int64",
			url:       "https://pkg.go.dev/time#Time.Unix", textPrefix: "Unix returns.",
		},
		{
			name: "builtin drops list", identifier: "builtin.make",
			output:    "package builtin // import \"builtin\"\n\nfunc make(t Type, size ...IntegerType) Type\n    Makes things.\n\n      - Slice: " + strings.Repeat("long ", 150) + "\n",
			title:     "make (builtin)",
			signature: "func make(t Type, size ...IntegerType) Type",
			url:       "https://pkg.go.dev/builtin#make", textPrefix: "Makes things.",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			entry, err := parseGoDoc(testCase.identifier, testCase.output)
			if err != nil {
				t.Fatal(err)
			}
			if entry.Title != testCase.title || entry.Signature != testCase.signature || entry.URL != testCase.url {
				t.Errorf("got %+v", entry)
			}
			if !strings.HasPrefix(entry.Text, testCase.textPrefix) {
				t.Errorf("text %q lacks prefix %q", entry.Text, testCase.textPrefix)
			}
			if len(entry.Text) > maximumCharacters+4 {
				t.Errorf("text too long: %d", len(entry.Text))
			}
		})
	}
}

func TestBuildTextCutsLongParagraph(t *testing.T) {
	text := buildText([]string{strings.Repeat("word ", 200)})
	if !strings.HasSuffix(text, " …") || len(text) > maximumCharacters+4 {
		t.Errorf("unexpected text of length %d", len(text))
	}
}

func TestRejectDuplicateKeys(t *testing.T) {
	err := rejectDuplicateKeys([]string{"strings.Builder.Grow", "bytes.Buffer.Grow"})
	if err == nil || !strings.Contains(err.Error(), "strings.Builder.Grow") || !strings.Contains(err.Error(), "bytes.Buffer.Grow") {
		t.Errorf("got %v", err)
	}
}
