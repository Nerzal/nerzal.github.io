import json
import os
import pathlib
import unittest

if os.environ.get("PRACTICE"):
    from practice import steps_to_goal
else:
    from solution import steps_to_goal

CASES = json.loads((pathlib.Path(__file__).parent.parent / "cases.json").read_text(encoding="utf-8"))


class StepsToGoalTest(unittest.TestCase):
    def test_cases(self) -> None:
        for case in CASES:
            with self.subTest(case["name"]):
                got = steps_to_goal(case["grid"])
                self.assertEqual(got, case["want"])


if __name__ == "__main__":
    unittest.main()
