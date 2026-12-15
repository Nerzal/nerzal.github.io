import json
import os
import pathlib
import unittest

if os.environ.get("PRACTICE"):
    from practice import order_tasks
else:
    from solution import order_tasks

CASES = json.loads((pathlib.Path(__file__).parent.parent / "cases.json").read_text(encoding="utf-8"))


class OrderTasksTest(unittest.TestCase):
    def test_cases(self) -> None:
        for case in CASES:
            with self.subTest(case["name"]):
                self.assertEqual(order_tasks(case["needs"]), (case["want"], case["blocked"]))


if __name__ == "__main__":
    unittest.main()
