package solution_unchecked

import (
	"bufio"
	"bytes"
	"io"
)

var errorPrefix = []byte("ERROR")

func CountErrors(input io.Reader) (int, error) {
	scanner := bufio.NewScanner(input)
	count := 0
	for scanner.Scan() {
		if bytes.HasPrefix(scanner.Bytes(), errorPrefix) {
			count++
		}
	}
	return count, nil
}
