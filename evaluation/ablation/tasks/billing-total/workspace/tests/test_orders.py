import unittest

from shop.orders import display_subtotal


class DisplaySubtotalTest(unittest.TestCase):
    def test_two_items(self):
        self.assertEqual(display_subtotal([{"price": "100"}, {"price": "250.5"}]), "350.50")


if __name__ == "__main__":
    unittest.main()
