"""Reference solution for exercise 006: binary search on the answer."""


def minimum_capacity(sizes: list[int], batches: int) -> int:
    """Return the smallest capacity with which the invoices, taken in order, fit into at most batches nights.

    Every size is positive. No invoices need capacity 0.
    """
    # The answer is at least the largest invoice and at most the sum of all of them.
    low = max(sizes, default=0)
    high = sum(sizes)
    while low < high:
        middle = low + (high - low) // 2
        if _nights_needed(sizes, middle) <= batches:
            high = middle
        else:
            low = middle + 1
    return low


def _nights_needed(sizes: list[int], capacity: int) -> int:
    """Greedily fill each night until the next invoice would not fit. capacity must be at least the largest size."""
    nights = 1
    load = 0
    for size in sizes:
        if load + size > capacity:
            nights += 1
            load = 0
        load += size
    return nights
