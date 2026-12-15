"""Reference solution for exercise 008: graph traversal from every unvisited node."""


def count_segments(nodes: int, links: list[list[int]]) -> int:
    """Return the number of groups of servers that can reach each other over cables.

    Servers are numbered 0 to nodes-1 and every cable works in both directions.
    """
    adjacency: list[list[int]] = [[] for _ in range(nodes)]
    for first, second in links:
        adjacency[first].append(second)
        adjacency[second].append(first)
    visited = [False] * nodes
    segments = 0
    for start in range(nodes):
        if visited[start]:
            continue
        segments += 1
        visited[start] = True
        # An explicit stack avoids Python's recursion limit on long chains.
        stack = [start]
        while stack:
            current = stack.pop()
            for neighbor in adjacency[current]:
                if not visited[neighbor]:
                    visited[neighbor] = True
                    stack.append(neighbor)
    return segments
