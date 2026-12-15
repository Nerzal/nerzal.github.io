"""Reference solution for exercise 013: an OrderedDict keeps the keys in usage order."""

from collections import OrderedDict


class LRUCache:
    """Keep at most capacity entries and evict the least recently used one."""

    def __init__(self, capacity: int) -> None:
        self._capacity = capacity
        # Last item is the most recently used key.
        self._items: OrderedDict[int, int] = OrderedDict()

    def get(self, key: int) -> int | None:
        """Return the value for key and mark it as most recently used. None on a miss."""
        if key not in self._items:
            return None
        self._items.move_to_end(key)
        return self._items[key]

    def put(self, key: int, value: int) -> None:
        """Store the value, mark the key as most recently used, evict the oldest key when full."""
        self._items[key] = value
        self._items.move_to_end(key)
        if len(self._items) > self._capacity:
            self._items.popitem(last=False)
