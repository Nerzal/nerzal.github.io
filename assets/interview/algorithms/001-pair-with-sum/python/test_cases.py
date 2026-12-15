import json
import os
import pathlib
import unittest

if os.environ.get("PRACTICE"):
    from practice import pair_with_sum
else:
    from solution import pair_with_sum

CASES = json.loads((pathlib.Path(__file__).parent.parent / "cases.json").read_text(encoding="utf-8"))


class PairWithSumTest(unittest.TestCase):
    def test_cases(self) -> None:
        for case in CASES:
            with self.subTest(case["name"]):
                got = pair_with_sum(case["amounts"], case["target"])
                want = tuple(case["want"]) if case["want"] is not None else None
                self.assertEqual(got, want)


if __name__ == "__main__":
    unittest.main()
