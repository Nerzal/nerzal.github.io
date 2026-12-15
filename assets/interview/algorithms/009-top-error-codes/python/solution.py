"""Reference solution for exercise 009: count in a dict, keep the k best with a heap."""

import heapq
from collections import Counter


def top_codes(codes: list[str], k: int) -> list[str]:
    """Return the k most frequent codes, highest count first.

    Codes with the same count come in alphabetical order.
    Return every distinct code when there are fewer than k, and an empty list when k <= 0.
    """
    if k <= 0:
        return []
    counts = Counter(codes)
    # nsmallest keeps a heap of size k internally: O(d log k) for d distinct codes.
    best = heapq.nsmallest(k, counts.items(), key=lambda item: (-item[1], item[0]))
    return [code for code, _ in best]
