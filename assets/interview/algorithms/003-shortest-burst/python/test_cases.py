import json
import os
import pathlib
import unittest

if os.environ.get("PRACTICE"):
    from practice import shortest_burst
else:
    from solution import shortest_burst

CASES = json.loads((pathlib.Path(__file__).parent.parent / "cases.json").read_text(encoding="utf-8"))


class ShortestBurstTest(unittest.TestCase):
    def test_cases(self) -> None:
        for case in CASES:
            with self.subTest(case["name"]):
                self.assertEqual(shortest_burst(case["perSecond"], case["threshold"]), case["want"])


if __name__ == "__main__":
    unittest.main()
