package main

import "testing"

func TestFrontMatterQuotesTitles(t *testing.T) {
	got := frontMatter(`Say "hi"`, "Ä ö", "code-analysis/001-x", "beginner", 1)
	want := "---\ntitle: \"Say \\\"hi\\\"\"\ndescription: \"Ä ö\"\nexercise: \"code-analysis/001-x\"\nlevel: \"beginner\"\nweight: 1\n---\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
