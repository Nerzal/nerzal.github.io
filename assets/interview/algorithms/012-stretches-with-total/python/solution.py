"""Reference solution for exercise 012: prefix sums and a dict of counts."""


def count_stretches(values: list[int], target: int) -> int:
    """Return how many contiguous stretches of values add up to target.

    Values may be negative.
    """
    # The empty prefix lets a stretch begin at the first value.
    seen: dict[int, int] = {0: 1}
    prefix = 0
    stretches = 0
    for value in values:
        prefix += value
        # Look up before storing, so a stretch is never empty.
        stretches += seen.get(prefix - target, 0)
        seen[prefix] = seen.get(prefix, 0) + 1
    return stretches
