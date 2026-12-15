import json
import os
import pathlib
import unittest

if os.environ.get("PRACTICE"):
    from practice import top_codes
else:
    from solution import top_codes

CASES = json.loads((pathlib.Path(__file__).parent.parent / "cases.json").read_text(encoding="utf-8"))


class TopCodesTest(unittest.TestCase):
    def test_cases(self) -> None:
        for case in CASES:
            with self.subTest(case["name"]):
                got = top_codes(case["codes"], case["k"])
                self.assertEqual(got, case["want"])


if __name__ == "__main__":
    unittest.main()
