import json
import os
import pathlib
import unittest

if os.environ.get("PRACTICE"):
    from practice import longest_unique_run
else:
    from solution import longest_unique_run

CASES = json.loads((pathlib.Path(__file__).parent.parent / "cases.json").read_text(encoding="utf-8"))


class LongestUniqueRunTest(unittest.TestCase):
    def test_cases(self) -> None:
        for case in CASES:
            with self.subTest(case["name"]):
                self.assertEqual(longest_unique_run(case["ids"]), case["want"])


if __name__ == "__main__":
    unittest.main()
