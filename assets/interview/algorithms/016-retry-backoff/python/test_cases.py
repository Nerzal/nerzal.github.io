import json
import os
import pathlib
import unittest

if os.environ.get("PRACTICE"):
    from practice import Policy, next_wait
else:
    from solution import Policy, next_wait

CASES = json.loads((pathlib.Path(__file__).parent.parent / "cases.json").read_text(encoding="utf-8"))


class NextWaitTest(unittest.TestCase):
    def test_cases(self) -> None:
        for case in CASES:
            with self.subTest(case["name"]):
                policy = Policy(case["maxAttempts"], case["baseMillis"], case["maxMillis"], tuple(case["retryable"]))
                got = next_wait(policy, case["attempt"], case["kind"])
                self.assertEqual(got, (case["wantWait"], case["wantRetry"]))


if __name__ == "__main__":
    unittest.main()
