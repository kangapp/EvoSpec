import unittest
from decimal import Decimal

import calc


class TestCalc(unittest.TestCase):
    def test_basic_rounding(self) -> None:
        self.assertEqual(calc.round_currency(Decimal("1.234")), Decimal("1.23"))
        self.assertEqual(calc.round_currency(Decimal("1.236")), Decimal("1.24"))
        self.assertEqual(calc.round_currency(Decimal("10.00")), Decimal("10.00"))


if __name__ == "__main__":
    unittest.main()
