import json
import os
import pathlib
import unittest

if os.environ.get("PRACTICE"):
    from practice import minimum_capacity
else:
    from solution import minimum_capacity

CASES = json.loads((pathlib.Path(__file__).parent.parent / "cases.json").read_text(encoding="utf-8"))


class MinimumCapacityTest(unittest.TestCase):
    def test_cases(self) -> None:
        for case in CASES:
            with self.subTest(case["name"]):
                self.assertEqual(minimum_capacity(case["sizes"], case["batches"]), case["want"])


if __name__ == "__main__":
    unittest.main()
