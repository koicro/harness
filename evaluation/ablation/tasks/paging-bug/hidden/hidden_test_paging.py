import unittest

from api import get_page
from paging import paginate


class PagingContractTest(unittest.TestCase):
    def test_page_after_last_is_empty(self):
        self.assertEqual(paginate(list(range(7)), 4, 3), [])

    def test_far_after_last_is_empty(self):
        self.assertEqual(paginate(list(range(7)), 99, 3), [])

    def test_exact_multiple(self):
        self.assertEqual(paginate(list(range(6)), 2, 3), [3, 4, 5])
        self.assertEqual(paginate(list(range(6)), 3, 3), [])

    def test_no_items(self):
        self.assertEqual(paginate([], 1, 3), [])

    def test_last_page_kept(self):
        self.assertEqual(paginate(list(range(7)), 3, 3), [6])

    def test_invalid_still_rejected(self):
        for page, per_page in ((0, 3), (-1, 3), (1, 0)):
            with self.assertRaises(ValueError):
                paginate(list(range(7)), page, per_page)

    def test_api_status(self):
        self.assertEqual(get_page(list(range(7)), 4, 3), {"status": 200, "items": []})
        self.assertEqual(get_page(list(range(7)), 0, 3)["status"], 400)


if __name__ == "__main__":
    unittest.main()
