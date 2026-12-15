"""Your attempt. Run: PRACTICE=1 python -m unittest (in this folder)."""


def order_tasks(needs: dict[str, list[str]]) -> tuple[list[str], list[str]]:
    """Return (order, blocked).

    Every task comes after the tasks it needs. Among tasks that are ready at the same time
    the alphabetically smallest runs first. A name that appears only as a dependency is a
    task without dependencies. With a cycle, order is empty and blocked lists the tasks
    that never became ready, sorted.
    """
    return [], []
