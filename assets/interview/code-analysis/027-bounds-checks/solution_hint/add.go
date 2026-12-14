package solution_hint

// Add checks the lengths once. Panics like the original if a or b is shorter than dst.
func Add(dst, a, b []int64) {
	if len(a) < len(dst) || len(b) < len(dst) {
		panic("solution_hint: input shorter than dst")
	}
	a = a[:len(dst)]
	b = b[:len(dst)]
	for i := range dst {
		dst[i] = a[i] + b[i]
	}
}
