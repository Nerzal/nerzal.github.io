"""Reference solution for exercise 005: a lower bound with binary search."""


def first_at_least(timestamps: list[int], start: int) -> int:
    """Return the index of the first timestamp that is at least start.

    Return len(timestamps) when every timestamp is older. timestamps must be sorted in ascending order.
    """
    # The answer lies in [low, high]. high = len(timestamps) is a valid answer: no line matches.
    low = 0
    high = len(timestamps)
    while low < high:
        middle = low + (high - low) // 2
        if timestamps[middle] < start:
            low = middle + 1
        else:
            high = middle
    return low
