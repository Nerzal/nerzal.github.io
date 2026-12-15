"""Your attempt. Run: PRACTICE=1 python -m unittest (in this folder)."""

from dataclasses import dataclass


@dataclass(frozen=True)
class Policy:
    max_attempts: int  # total number of tries, the first one included
    base_millis: int  # wait after the first failure, at least 1
    max_millis: int  # cap for every wait
    retryable: tuple[str, ...]  # error kinds that are worth another try


def next_wait(policy: Policy, attempt: int, kind: str) -> tuple[int, bool]:
    """Return (wait_millis, retry) after attempt number attempt (from 1) failed with the given kind.

    When retry is False the wait is 0.
    """
    return 0, False
