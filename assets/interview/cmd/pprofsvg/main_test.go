package main

import (
	"strings"
	"testing"
)

func TestWithoutLocalPathsDropsBuildID(t *testing.T) {
	legend := `label="File: x.test.exe\lBuild ID: C:\\Users\\someone\\Temp\\x.test.exe2026-12-14 20:19:54 +0100 CET\lType: cpu\l"`
	got := string(withoutLocalPaths([]byte(legend)))
	if strings.Contains(got, "Users") || !strings.Contains(got, `File: x.test.exe\lType: cpu\l`) {
		t.Fatalf("got %s", got)
	}
}
