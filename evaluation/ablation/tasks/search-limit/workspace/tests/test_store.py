import unittest

from catalog.store import Store, list_items, search


class StoreTest(unittest.TestCase):
    def setUp(self):
        self.store = Store([f"item-{i}" for i in range(30)])

    def test_list_default(self):
        self.assertEqual(len(list_items(self.store)), 20)

    def test_search(self):
        self.assertEqual(search(self.store, "item-2", 3), ["item-2", "item-20", "item-21"])


if __name__ == "__main__":
    unittest.main()
