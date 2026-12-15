"""Reference solution for exercise 010: sort by start, then one sweep."""


def merge_windows(windows: list[list[int]]) -> list[tuple[int, int]]:
    """Merge overlapping or touching [start, end] windows and return them sorted by start.

    sorted() works on a copy, so the caller's list keeps its order.
    """
    merged: list[tuple[int, int]] = []
    for start, end in sorted(windows):
        if merged and start <= merged[-1][1]:
            merged[-1] = (merged[-1][0], max(merged[-1][1], end))
        else:
            merged.append((start, end))
    return merged
