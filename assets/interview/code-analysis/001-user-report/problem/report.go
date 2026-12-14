package problem

import (
	"fmt"
	"regexp"
)

type User struct {
	Name  string
	Email string
}

func FormatUserReport(users []User) string {
	report := ""
	for _, user := range users {
		emailPattern := regexp.MustCompile(`(?i)^[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}$`)
		if emailPattern.MatchString(user.Email) {
			report += fmt.Sprintf("%s <%s>\n", user.Name, user.Email)
		}
	}
	return report
}
