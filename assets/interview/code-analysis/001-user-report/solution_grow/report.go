package solution_grow

import (
	"regexp"
	"strings"
)

type User struct {
	Name  string
	Email string
}

var emailPattern = regexp.MustCompile(`(?i)^[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}$`)

func FormatUserReport(users []User) string {
	size := 0
	for _, user := range users {
		size += len(user.Name) + len(user.Email) + 4
	}
	var report strings.Builder
	report.Grow(size)
	for _, user := range users {
		if emailPattern.MatchString(user.Email) {
			report.WriteString(user.Name)
			report.WriteString(" <")
			report.WriteString(user.Email)
			report.WriteString(">\n")
		}
	}
	return report.String()
}
