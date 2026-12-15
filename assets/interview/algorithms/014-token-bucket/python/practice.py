"""Your attempt. Run: PRACTICE=1 python -m unittest (in this folder)."""


class TokenBucket:
    """Allow a burst of up to capacity calls, then one call per refill interval."""

    def __init__(self, capacity: int, refill_every_millis: int, start: int) -> None:
        pass

    def allow(self, now: int) -> bool:
        """Take one token if there is one. now is the current time in milliseconds."""
        return False
