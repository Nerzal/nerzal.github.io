"""Reference solution for exercise 001: one pass over the amounts with a dict."""


def pair_with_sum(amounts: list[int], target: int) -> tuple[int, int] | None:
    """Return indices (first, second), first < second, of two amounts that add up to target.

    With several pairs pick the smallest second index, then the smallest first index.
    Return None when no pair exists.
    """
    first_index: dict[int, int] = {}
    for index, amount in enumerate(amounts):
        # Look up before storing, so an amount never pairs with itself.
        earlier = first_index.get(target - amount)
        if earlier is not None:
            return earlier, index
        first_index.setdefault(amount, index)
    return None
