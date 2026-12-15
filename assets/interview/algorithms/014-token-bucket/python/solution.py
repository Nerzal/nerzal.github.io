"""Reference solution for exercise 014: a token bucket with an injected clock."""


class TokenBucket:
    """Allow a burst of up to capacity calls, then one call per refill interval."""

    def __init__(self, capacity: int, refill_every_millis: int, start: int) -> None:
        self._capacity = capacity
        self._interval = refill_every_millis
        self._tokens = capacity
        self._last_refill = start

    def allow(self, now: int) -> bool:
        """Take one token if there is one. now is the current time in milliseconds."""
        self._refill(now)
        if self._tokens == 0:
            return False
        self._tokens -= 1
        return True

    def _refill(self, now: int) -> None:
        if now <= self._last_refill:
            return
        gained = (now - self._last_refill) // self._interval
        self._tokens = min(self._capacity, self._tokens + gained)
        # Move the mark by whole intervals only, so the remainder keeps counting towards the next token.
        self._last_refill += gained * self._interval
        if self._tokens == self._capacity:
            # A full bucket has no partial credit to keep.
            self._last_refill = now
