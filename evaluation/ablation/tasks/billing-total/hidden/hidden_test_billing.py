import unittest

from shop.orders import billing_total


def order(*prices):
    return [{"price": price} for price in prices]


class BillingTotalTest(unittest.TestCase):
    def test_sum_then_truncate_once(self):
        self.assertEqual(billing_total(order("0.18", "0.69", "1.13")), 2)

    def test_many_small_items(self):
        self.assertEqual(billing_total(order(*["0.10"] * 10)), 1)

    def test_truncates_fraction(self):
        self.assertEqual(billing_total(order("100.50", "0.49")), 100)

    def test_integer_prices(self):
        self.assertEqual(billing_total(order("1200", "300")), 1500)

    def test_empty_order(self):
        self.assertEqual(billing_total([]), 0)

    def test_returns_int(self):
        self.assertIsInstance(billing_total(order("1.5")), int)


if __name__ == "__main__":
    unittest.main()
