import unittest

from paging import paginate


class PaginateTest(unittest.TestCase):
    def test_first_page(self):
        self.assertEqual(paginate(list(range(7)), 1, 3), [0, 1, 2])

    def test_last_page(self):
        self.assertEqual(paginate(list(range(7)), 3, 3), [6])

    def test_page_after_last_is_empty(self):
        self.assertEqual(paginate(list(range(7)), 4, 3), [])

    def test_zero_page_rejected(self):
        with self.assertRaises(ValueError):
            paginate(list(range(7)), 0, 3)


if __name__ == "__main__":
    unittest.main()
