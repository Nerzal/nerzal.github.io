import json
import os
import pathlib
import unittest

if os.environ.get("PRACTICE"):
    from practice import count_stretches
else:
    from solution import count_stretches

CASES = json.loads((pathlib.Path(__file__).parent.parent / "cases.json").read_text(encoding="utf-8"))


class CountStretchesTest(unittest.TestCase):
    def test_cases(self) -> None:
        for case in CASES:
            with self.subTest(case["name"]):
                got = count_stretches(case["values"], case["target"])
                self.assertEqual(got, case["want"])


if __name__ == "__main__":
    unittest.main()
