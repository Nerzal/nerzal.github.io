package solution_min

// Add truncates silently to the shortest input instead of panicking.
func Add(dst, a, b []int64) {
	n := min(len(dst), len(a), len(b))
	dst, a, b = dst[:n], a[:n], b[:n]
	for i := range dst {
		dst[i] = a[i] + b[i]
	}
}
