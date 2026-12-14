package problem

import (
	"io"
	"strings"
)

func CountErrors(input io.Reader) (int, error) {
	data, err := io.ReadAll(input)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "ERROR") {
			count++
		}
	}
	return count, nil
}
