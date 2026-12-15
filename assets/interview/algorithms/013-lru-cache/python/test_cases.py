import json
import os
import pathlib
import unittest

if os.environ.get("PRACTICE"):
    from practice import LRUCache
else:
    from solution import LRUCache

CASES = json.loads((pathlib.Path(__file__).parent.parent / "cases.json").read_text(encoding="utf-8"))


class LRUCacheTest(unittest.TestCase):
    def test_cases(self) -> None:
        for case in CASES:
            with self.subTest(case["name"]):
                cache = LRUCache(case["capacity"])
                for operation, key, value in case["ops"]:
                    if operation == "put":
                        cache.put(key, value)
                    else:
                        self.assertEqual(cache.get(key), value)


if __name__ == "__main__":
    unittest.main()
