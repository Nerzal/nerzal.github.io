import json
import os
import pathlib
import unittest

if os.environ.get("PRACTICE"):
    from practice import count_pairs_within_budget
else:
    from solution import count_pairs_within_budget

CASES = json.loads((pathlib.Path(__file__).parent.parent / "cases.json").read_text(encoding="utf-8"))


class CountPairsWithinBudgetTest(unittest.TestCase):
    def test_cases(self) -> None:
        for case in CASES:
            with self.subTest(case["name"]):
                self.assertEqual(count_pairs_within_budget(case["prices"], case["budget"]), case["want"])


if __name__ == "__main__":
    unittest.main()
