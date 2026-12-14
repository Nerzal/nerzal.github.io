package solution_reader

import (
	"bufio"
	"bytes"
	"io"
)

var errorPrefix = []byte("ERROR")

func CountErrors(input io.Reader) (int, error) {
	reader := bufio.NewReader(input)
	count := 0
	atLineStart := true
	for {
		fragment, isPrefix, err := reader.ReadLine()
		if err == io.EOF {
			return count, nil
		}
		if err != nil {
			return count, err
		}
		if atLineStart && bytes.HasPrefix(fragment, errorPrefix) {
			count++
		}
		atLineStart = !isPrefix
	}
}
