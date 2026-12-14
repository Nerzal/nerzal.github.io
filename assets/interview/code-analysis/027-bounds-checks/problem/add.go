package problem

// Add stores a[i]+b[i] in dst for every row of dst.
func Add(dst, a, b []int64) {
	for i := range dst {
		dst[i] = a[i] + b[i]
	}
}
