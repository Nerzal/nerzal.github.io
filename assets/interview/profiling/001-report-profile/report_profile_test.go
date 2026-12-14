package reportprofile_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"nerzal.github.io/interview/code-analysis/001-user-report/problem"
)

var emailPattern = regexp.MustCompile(`(?i)^[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}$`)

func testUsers(count int) []problem.User {
	users := make([]problem.User, count)
	for index := range users {
		users[index] = problem.User{Name: fmt.Sprintf("User %d", index), Email: fmt.Sprintf("User%d@Example.com", index)}
	}
	return append(users, problem.User{Name: "Broken", Email: "not-an-address"})
}

// regexHoistedOnly fixes the per-user compile and keeps the += concatenation.
func regexHoistedOnly(users []problem.User) string {
	report := ""
	for _, user := range users {
		if emailPattern.MatchString(user.Email) {
			report += fmt.Sprintf("%s <%s>\n", user.Name, user.Email)
		}
	}
	return report
}

// builderOnly fixes the concatenation and keeps the per-user compile.
func builderOnly(users []problem.User) string {
	var report strings.Builder
	for _, user := range users {
		pattern := regexp.MustCompile(`(?i)^[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}$`)
		if pattern.MatchString(user.Email) {
			fmt.Fprintf(&report, "%s <%s>\n", user.Name, user.Email)
		}
	}
	return report.String()
}

func TestVariantsMatchProblem(t *testing.T) {
	users := testUsers(50)
	want := problem.FormatUserReport(users)
	if regexHoistedOnly(users) != want || builderOnly(users) != want {
		t.Fatal("variants must produce the same report")
	}
}

func BenchmarkProblem(b *testing.B) {
	users := testUsers(1000)
	for b.Loop() {
		problem.FormatUserReport(users)
	}
}

func BenchmarkRegexHoistedOnly(b *testing.B) {
	users := testUsers(1000)
	for b.Loop() {
		regexHoistedOnly(users)
	}
}

func BenchmarkBuilderOnly(b *testing.B) {
	users := testUsers(1000)
	for b.Loop() {
		builderOnly(users)
	}
}

func BenchmarkBothFixed(b *testing.B) {
	users := testUsers(1000)
	for b.Loop() {
		var report strings.Builder
		for _, user := range users {
			if emailPattern.MatchString(user.Email) {
				fmt.Fprintf(&report, "%s <%s>\n", user.Name, user.Email)
			}
		}
		_ = report.String()
	}
}
