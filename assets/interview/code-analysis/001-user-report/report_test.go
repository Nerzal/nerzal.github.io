package userreport_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"nerzal.github.io/interview/code-analysis/001-user-report/problem"
	"nerzal.github.io/interview/code-analysis/001-user-report/solution_grow"
	"nerzal.github.io/interview/code-analysis/001-user-report/solution_join"
	"nerzal.github.io/interview/code-analysis/001-user-report/solution_parallel"
)

func testUsers(count int) []problem.User {
	users := make([]problem.User, count)
	for index := range users {
		users[index] = problem.User{Name: fmt.Sprintf("User %d", index), Email: fmt.Sprintf("User%d@Example.com", index)}
	}
	users = append(users, problem.User{Name: "Broken", Email: "not-an-address"})
	return users
}

func convert[T any](users []problem.User, build func(name, email string) T) []T {
	result := make([]T, len(users))
	for index, user := range users {
		result[index] = build(user.Name, user.Email)
	}
	return result
}

func growUsers(users []problem.User) []solution_grow.User {
	return convert(users, func(name, email string) solution_grow.User { return solution_grow.User{Name: name, Email: email} })
}

func joinUsers(users []problem.User) []solution_join.User {
	return convert(users, func(name, email string) solution_join.User { return solution_join.User{Name: name, Email: email} })
}

func parallelUsers(users []problem.User) []solution_parallel.User {
	return convert(users, func(name, email string) solution_parallel.User {
		return solution_parallel.User{Name: name, Email: email}
	})
}

func sortedLines(report string) string {
	lines := strings.Split(strings.TrimSuffix(report, "\n"), "\n")
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

// The valid solutions must produce byte-identical output; the parallel one only the same set of lines.
func TestSolutionsMatchProblem(t *testing.T) {
	for _, count := range []int{0, 1, 50} {
		users := testUsers(count)
		want := problem.FormatUserReport(users)
		if got := solution_grow.FormatUserReport(growUsers(users)); got != want {
			t.Fatalf("grow differs for %d users", count)
		}
		if got := solution_join.FormatUserReport(joinUsers(users)); got != want {
			t.Fatalf("join differs for %d users", count)
		}
		if got := solution_parallel.FormatUserReport(parallelUsers(users)); sortedLines(got) != sortedLines(want) {
			t.Fatalf("parallel has different lines for %d users", count)
		}
	}
}

func BenchmarkReport(b *testing.B) {
	users := testUsers(1000)
	grow, join, parallel := growUsers(users), joinUsers(users), parallelUsers(users)
	b.Run("problem", func(b *testing.B) {
		for b.Loop() {
			problem.FormatUserReport(users)
		}
	})
	b.Run("solution_grow", func(b *testing.B) {
		for b.Loop() {
			solution_grow.FormatUserReport(grow)
		}
	})
	b.Run("solution_join", func(b *testing.B) {
		for b.Loop() {
			solution_join.FormatUserReport(join)
		}
	})
	b.Run("solution_parallel", func(b *testing.B) {
		for b.Loop() {
			solution_parallel.FormatUserReport(parallel)
		}
	})
}
