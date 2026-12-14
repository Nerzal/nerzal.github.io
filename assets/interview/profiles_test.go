package interview_test

import (
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// localUser matches a home directory in a build path; scrubbed profiles use the placeholder user "dev01".
var localUser = regexp.MustCompile(`Users[\\/]([^\\/]+)[\\/]`)

// Profiles are offered as downloads, so the build paths inside them must not name the author's account.
func TestProfilesHideLocalUser(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("*", "*", "*.pprof"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		for _, match := range localUser.FindAllSubmatch(readProfile(t, path), -1) {
			if string(match[1]) != "dev01" {
				t.Errorf("%s contains the local user %q; replace it with the same-length placeholder dev01", path, match[1])
				break
			}
		}
	}
}

func readProfile(t *testing.T, path string) []byte {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	content, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return content
}
