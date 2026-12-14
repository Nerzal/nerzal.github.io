package solution_reslice

// Add reslices the inputs to the length of dst, which also panics if one is shorter.
func Add(dst, a, b []int64) {
	a = a[:len(dst)]
	b = b[:len(dst)]
	for i := range dst {
		dst[i] = a[i] + b[i]
	}
}
