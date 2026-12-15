import json
import os
import pathlib
import unittest

if os.environ.get("PRACTICE"):
    from practice import first_at_least
else:
    from solution import first_at_least

CASES = json.loads((pathlib.Path(__file__).parent.parent / "cases.json").read_text(encoding="utf-8"))


class FirstAtLeastTest(unittest.TestCase):
    def test_cases(self) -> None:
        for case in CASES:
            with self.subTest(case["name"]):
                self.assertEqual(first_at_least(case["timestamps"], case["start"]), case["want"])


if __name__ == "__main__":
    unittest.main()
