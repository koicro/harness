import unittest

from catalog.reports import preview
from catalog.store import Store, search


class SearchContractTest(unittest.TestCase):
    def setUp(self):
        self.store = Store([f"item-{i}" for i in range(30)])

    def test_zero_limit_returns_empty(self):
        self.assertEqual(search(self.store, "item", 0), [])

    def test_zero_limit_with_offset_returns_empty(self):
        self.assertEqual(search(self.store, "item", 0, offset=5), [])

    def test_disabled_preview_is_empty(self):
        self.assertEqual(preview(self.store, "item", enabled=False), [])

    def test_omitted_limit_uses_default(self):
        self.assertEqual(len(search(self.store, "item")), 20)

    def test_offset(self):
        self.assertEqual(search(self.store, "item-2", 2, offset=1), ["item-20", "item-21"])

    def test_negative_limit_rejected(self):
        with self.assertRaises(ValueError):
            search(self.store, "item", -1)


if __name__ == "__main__":
    unittest.main()
