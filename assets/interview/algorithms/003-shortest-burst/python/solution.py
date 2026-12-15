"""Reference solution for exercise 003: a sliding window over positive counts."""


def shortest_burst(per_second: list[int], threshold: int) -> int:
    """Return the length of the shortest run of consecutive seconds whose bytes add up to at least threshold.

    Return 0 when no run reaches it. All counts are positive and threshold is at least 1.
    """
    best = 0
    total = 0
    start = 0
    for end, size in enumerate(per_second):
        total += size
        # Positive counts: dropping the oldest second can only lower the total.
        while total >= threshold:
            length = end - start + 1
            if best == 0 or length < best:
                best = length
            total -= per_second[start]
            start += 1
    return best
