import json
import os
import pathlib
import unittest

if os.environ.get("PRACTICE"):
    from practice import count_segments
else:
    from solution import count_segments

CASES = json.loads((pathlib.Path(__file__).parent.parent / "cases.json").read_text(encoding="utf-8"))


class CountSegmentsTest(unittest.TestCase):
    def test_cases(self) -> None:
        for case in CASES:
            with self.subTest(case["name"]):
                got = count_segments(case["nodes"], case["links"])
                self.assertEqual(got, case["want"])


if __name__ == "__main__":
    unittest.main()
