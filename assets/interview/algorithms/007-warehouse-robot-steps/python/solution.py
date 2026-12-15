"""Reference solution for exercise 007: breadth-first search on a grid."""

from collections import deque


def steps_to_goal(grid: list[str]) -> int:
    """Return the fewest steps from the top-left to the bottom-right cell.

    Cells marked '#' are blocked and the robot moves up, down, left or right.
    Return -1 when the goal cannot be reached.
    """
    if not grid or not grid[0]:
        return -1
    height, width = len(grid), len(grid[0])
    goal = (height - 1, width - 1)
    if grid[0][0] == "#" or grid[goal[0]][goal[1]] == "#":
        return -1
    steps = {(0, 0): 0}
    queue = deque([(0, 0)])
    while queue:
        row, column = queue.popleft()
        if (row, column) == goal:
            return steps[(row, column)]
        for next_row, next_column in ((row - 1, column), (row + 1, column), (row, column - 1), (row, column + 1)):
            if not (0 <= next_row < height and 0 <= next_column < width):
                continue
            # Mark on enqueue, so every cell enters the queue at most once.
            if grid[next_row][next_column] == "#" or (next_row, next_column) in steps:
                continue
            steps[(next_row, next_column)] = steps[(row, column)] + 1
            queue.append((next_row, next_column))
    return -1
