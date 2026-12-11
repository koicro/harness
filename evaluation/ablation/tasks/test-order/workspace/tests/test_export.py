import unittest

from report.export import export_usd


class ExportTest(unittest.TestCase):
    def test_usd(self):
        self.assertEqual(export_usd([1, 2.5]), ["1.00 USD", "2.50 USD"])


if __name__ == "__main__":
    unittest.main()
