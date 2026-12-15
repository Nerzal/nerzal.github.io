"""Reference solution for exercise 004: two pointers on sorted prices."""


def count_pairs_within_budget(prices: list[int], budget: int) -> int:
    """Count the pairs of indices i < j whose prices add up to at most budget.

    prices must be sorted in ascending order.
    """
    count = 0
    left = 0
    right = len(prices) - 1
    while left < right:
        if prices[left] + prices[right] <= budget:
            # Every item between left and right is at most as expensive as the right one, so all of them fit with left.
            count += right - left
            left += 1
        else:
            right -= 1
    return count
