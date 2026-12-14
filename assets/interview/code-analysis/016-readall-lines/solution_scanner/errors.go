package solution_scanner

import (
	"bufio"
	"bytes"
	"io"
)

const maximumLineBytes = 1 << 20

var errorPrefix = []byte("ERROR")

func CountErrors(input io.Reader) (int, error) {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 0, 64*1024), maximumLineBytes)
	count := 0
	for scanner.Scan() {
		if bytes.HasPrefix(scanner.Bytes(), errorPrefix) {
			count++
		}
	}
	return count, scanner.Err()
}
