package problem

// Shape is called through an interface in the hot loop.
type Shape interface {
	Area() float64
}

type Circle struct{ Radius float64 }

type Square struct{ Side float64 }

func (circle Circle) Area() float64 { return 3.14159 * circle.Radius * circle.Radius }

func (square Square) Area() float64 { return square.Side * square.Side }

// Shapes returns a mix in which 9 of 10 shapes are circles, like a workload dominated by one implementation.
func Shapes(count int) []Shape {
	shapes := make([]Shape, count)
	for index := range shapes {
		if index%10 == 9 {
			shapes[index] = Square{Side: float64(index%7 + 1)}
		} else {
			shapes[index] = Circle{Radius: float64(index%5 + 1)}
		}
	}
	return shapes
}

// Total sums a score per shape. Both the interface call and score sit in the hot loop.
func Total(shapes []Shape) float64 {
	total := 0.0
	for _, shape := range shapes {
		total += score(shape.Area())
	}
	return total
}

// score is larger than the compiler's default inlining budget, so it stays a real call without a profile.
func score(area float64) float64 {
	switch {
	case area < 2:
		area = area*1.5 + 0.25
	case area < 10:
		area = area*1.25 + 1.5
	case area < 50:
		area = area*1.125 + 4.75
	default:
		area = area*1.0625 + 9.5
	}
	if area > 100 {
		area -= 3.5
	} else if area > 60 {
		area -= 1.75
	}
	if int(area)%3 == 0 {
		area += 0.125
	} else if int(area)%3 == 1 {
		area -= 0.0625
	}
	return area*0.5 + float64(int(area)&7)
}

// TotalArea only sums the areas: here the call overhead is a large share of the work.
func TotalArea(shapes []Shape) float64 {
	total := 0.0
	for _, shape := range shapes {
		total += shape.Area()
	}
	return total
}
