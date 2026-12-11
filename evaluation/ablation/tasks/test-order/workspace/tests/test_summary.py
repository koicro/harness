import unittest

from report.summary import format_amount


class SummaryTest(unittest.TestCase):
    def test_yen(self):
        self.assertEqual(format_amount(1500), "1500 JPY")


if __name__ == "__main__":
    unittest.main()
