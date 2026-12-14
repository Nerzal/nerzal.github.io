package solution_join

import (
	"regexp"
	"strings"
	"sync"
)

type User struct {
	Name  string
	Email string
}

var emailPattern = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`(?i)^[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}$`)
})

func FormatUserReport(users []User) string {
	pattern := emailPattern()
	lines := make([]string, 0, len(users))
	for _, user := range users {
		if pattern.MatchString(user.Email) {
			lines = append(lines, user.Name+" <"+user.Email+">\n")
		}
	}
	return strings.Join(lines, "")
}
