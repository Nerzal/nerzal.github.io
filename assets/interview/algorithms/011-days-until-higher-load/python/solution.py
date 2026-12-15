"""Reference solution for exercise 011: a monotonic stack of open days."""


def days_until_higher(loads: list[int]) -> list[int]:
    """Return for every day the number of days until a day with a strictly higher load.

    A day with no higher day after it gets 0.
    """
    waits = [0] * len(loads)
    # Indices whose answer is still open. Their loads never increase from bottom to top.
    open_days: list[int] = []
    for today, load in enumerate(loads):
        while open_days and loads[open_days[-1]] < load:
            earlier = open_days.pop()
            waits[earlier] = today - earlier
        open_days.append(today)
    return waits
