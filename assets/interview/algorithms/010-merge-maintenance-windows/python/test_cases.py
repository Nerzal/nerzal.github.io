import json
import os
import pathlib
import unittest

if os.environ.get("PRACTICE"):
    from practice import merge_windows
else:
    from solution import merge_windows

CASES = json.loads((pathlib.Path(__file__).parent.parent / "cases.json").read_text(encoding="utf-8"))


class MergeWindowsTest(unittest.TestCase):
    def test_cases(self) -> None:
        for case in CASES:
            with self.subTest(case["name"]):
                got = [list(window) for window in merge_windows(case["windows"])]
                self.assertEqual(got, case["want"])


if __name__ == "__main__":
    unittest.main()
