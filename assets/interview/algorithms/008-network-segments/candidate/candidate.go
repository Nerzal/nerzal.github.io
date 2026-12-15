// Package candidate holds a solution written under interview pressure. It fails one test.
package candidate

// CountSegments returns the number of groups of servers that can reach each other.
func CountSegments(nodes int, links [][2]int) int {
	adjacency := make([][]int, nodes)
	for _, link := range links {
		adjacency[link[0]] = append(adjacency[link[0]], link[1])
	}
	visited := make([]bool, nodes)
	segments := 0
	for start := range nodes {
		if visited[start] {
			continue
		}
		segments++
		visited[start] = true
		stack := []int{start}
		for len(stack) > 0 {
			current := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, neighbor := range adjacency[current] {
				if !visited[neighbor] {
					visited[neighbor] = true
					stack = append(stack, neighbor)
				}
			}
		}
	}
	return segments
}
