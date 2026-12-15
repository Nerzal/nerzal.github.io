"""Reference solution for exercise 016: exponential backoff with a cap, without jitter."""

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
    if attempt >= policy.max_attempts or kind not in policy.retryable:
        return 0, False
    return _backoff(policy, attempt), True


def _backoff(policy: Policy, attempt: int) -> int:
    wait = policy.base_millis
    # Stop doubling at the cap, so a huge attempt number stays cheap.
    step = 1
    while step < attempt and wait < policy.max_millis:
        wait *= 2
        step += 1
    return min(wait, policy.max_millis)
