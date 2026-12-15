// Package networksegments is the reference solution for exercise 008: graph traversal from every unvisited node.
package networksegments

// CountSegments returns the number of groups of servers that can reach each other over cables.
// Servers are numbered 0 to nodes-1 and every cable works in both directions.
func CountSegments(nodes int, links [][2]int) int {
	adjacency := make([][]int, nodes)
	for _, link := range links {
		adjacency[link[0]] = append(adjacency[link[0]], link[1])
		adjacency[link[1]] = append(adjacency[link[1]], link[0])
	}
	visited := make([]bool, nodes)
	segments := 0
	for start := range nodes {
		if visited[start] {
			continue
		}
		segments++
		visited[start] = true
		// An explicit stack avoids deep recursion on long chains.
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
