package escape

type point struct{ x, y int }

var sink *point

func sum() int {
	local := point{1, 2}
	return local.x + local.y
}

func newPoint() *point {
	local := point{1, 2}
	return &local
}

func keep() {
	sink = newPoint()
}

func inlined() int {
	point := newPoint()
	return point.x
}
