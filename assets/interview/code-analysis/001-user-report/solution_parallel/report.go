package solution_parallel

import (
	"fmt"
	"regexp"
	"sync"
)

type User struct {
	Name  string
	Email string
}

func FormatUserReport(users []User) string {
	var (
		mu     sync.Mutex
		wg     sync.WaitGroup
		report string
	)
	for _, user := range users {
		wg.Go(func() {
			emailPattern := regexp.MustCompile(`(?i)^[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}$`)
			if emailPattern.MatchString(user.Email) {
				mu.Lock()
				report += fmt.Sprintf("%s <%s>\n", user.Name, user.Email)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return report
}
