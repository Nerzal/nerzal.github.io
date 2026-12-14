package solution_alloc

import "strconv"

// Handle appends into a stack buffer. The 16 numbers of up to 10 digits plus separators fit in 256 bytes.
func Handle(id int) int {
	var storage [256]byte
	line := storage[:0]
	for offset := range 16 {
		if offset > 0 {
			line = append(line, ',')
		}
		line = strconv.AppendInt(line, int64(id+offset), 10)
	}
	return len(line)
}
