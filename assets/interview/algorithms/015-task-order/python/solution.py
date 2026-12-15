"""Reference solution for exercise 015: Kahn's algorithm with a min-heap for the tie-break."""

import heapq


def order_tasks(needs: dict[str, list[str]]) -> tuple[list[str], list[str]]:
    """Return (order, blocked).

    Every task comes after the tasks it needs. Among tasks that are ready at the same time
    the alphabetically smallest runs first. A name that appears only as a dependency is a
    task without dependencies. With a cycle, order is empty and blocked lists the tasks
    that never became ready, sorted.
    """
    waiting_for: dict[str, int] = {}
    dependents: dict[str, list[str]] = {}
    for task, dependencies in needs.items():
        waiting_for.setdefault(task, 0)
        for dependency in dependencies:
            waiting_for.setdefault(dependency, 0)
            waiting_for[task] += 1
            dependents.setdefault(dependency, []).append(task)

    ready = [task for task, count in waiting_for.items() if count == 0]
    heapq.heapify(ready)
    order: list[str] = []
    while ready:
        task = heapq.heappop(ready)
        order.append(task)
        for dependent in dependents.get(task, []):
            waiting_for[dependent] -= 1
            if waiting_for[dependent] == 0:
                heapq.heappush(ready, dependent)

    if len(order) == len(waiting_for):
        return order, []
    return [], sorted(task for task, count in waiting_for.items() if count > 0)
