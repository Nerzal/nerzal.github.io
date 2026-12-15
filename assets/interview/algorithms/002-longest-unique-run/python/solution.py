"""Reference solution for exercise 002: a sliding window with a last-seen dict."""


def longest_unique_run(ids: list[str]) -> int:
    """Return the length of the longest run of consecutive ids in which no id appears twice."""
    last_index: dict[str, int] = {}
    best = 0
    start = 0
    for index, request_id in enumerate(ids):
        # An earlier copy only matters while it still lies inside the window.
        previous = last_index.get(request_id)
        if previous is not None and previous >= start:
            start = previous + 1
        last_index[request_id] = index
        best = max(best, index - start + 1)
    return best
