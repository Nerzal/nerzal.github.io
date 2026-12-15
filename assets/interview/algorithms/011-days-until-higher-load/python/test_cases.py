import json
import os
import pathlib
import unittest

if os.environ.get("PRACTICE"):
    from practice import days_until_higher
else:
    from solution import days_until_higher

CASES = json.loads((pathlib.Path(__file__).parent.parent / "cases.json").read_text(encoding="utf-8"))


class DaysUntilHigherTest(unittest.TestCase):
    def test_cases(self) -> None:
        for case in CASES:
            with self.subTest(case["name"]):
                got = days_until_higher(case["loads"])
                self.assertEqual(got, case["want"])


if __name__ == "__main__":
    unittest.main()
