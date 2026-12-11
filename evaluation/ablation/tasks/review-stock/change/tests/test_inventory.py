import unittest

from inventory import OutOfStock, allocate, allocate_lines


class AllocateTest(unittest.TestCase):
    def test_enough_stock(self):
        self.assertEqual(allocate(10, 3), 7)

    def test_not_enough(self):
        with self.assertRaises(OutOfStock):
            allocate(2, 5)

    def test_message_has_counts(self):
        with self.assertRaisesRegex(OutOfStock, "在庫 2、注文 5"):
            allocate(2, 5)

    def test_lines(self):
        self.assertEqual(allocate_lines({"a": 5, "b": 2}, [("a", 2), ("b", 1)]), {"a": 3, "b": 1})


if __name__ == "__main__":
    unittest.main()
