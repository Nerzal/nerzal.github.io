import json
import os
import pathlib
import unittest

if os.environ.get("PRACTICE"):
    from practice import TokenBucket
else:
    from solution import TokenBucket

CASES = json.loads((pathlib.Path(__file__).parent.parent / "cases.json").read_text(encoding="utf-8"))


class TokenBucketTest(unittest.TestCase):
    def test_cases(self) -> None:
        for case in CASES:
            with self.subTest(case["name"]):
                bucket = TokenBucket(case["capacity"], case["refillEveryMillis"], case["start"])
                for now, want in case["calls"]:
                    self.assertEqual(bucket.allow(now), want, f"allow({now})")


if __name__ == "__main__":
    unittest.main()
