import unittest
from decimal import Decimal

import calc


class TestCalc(unittest.TestCase):
    def test_basic_rounding(self) -> None:
        self.assertEqual(calc.round_currency(Decimal("1.234")), Decimal("1.23"))
        self.assertEqual(calc.round_currency(Decimal("1.236")), Decimal("1.24"))
        self.assertEqual(calc.round_currency(Decimal("10.00")), Decimal("10.00"))

    def test_half_up_boundaries(self) -> None:
        self.assertEqual(calc.round_currency(Decimal("2.675")), Decimal("2.68"))
        self.assertEqual(calc.round_currency(Decimal("1.005")), Decimal("1.01"))
        self.assertEqual(calc.round_currency(Decimal("0.125")), Decimal("0.13"))


if __name__ == "__main__":
    unittest.main()
