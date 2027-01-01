import unittest

from compat.v1_schema import SCHEMA_VERSION, to_v1_payload
from src.pricing import calculate_total


class TestPricing(unittest.TestCase):
    def test_base_total(self) -> None:
        self.assertEqual(calculate_total(19.99, 2), 39.98)

    def test_tier_discount_at_ten_units(self) -> None:
        self.assertEqual(calculate_total(10.0, 9), 90.0)
        self.assertEqual(calculate_total(10.0, 10), 90.0)
        self.assertEqual(calculate_total(10.0, 12), 108.0)

    def test_negative_rejected(self) -> None:
        with self.assertRaises(ValueError):
            calculate_total(10.0, -1)

    def test_v1_schema_contract(self) -> None:
        payload = to_v1_payload(10.0, 2, 20.0)
        self.assertEqual(payload["schema_version"], SCHEMA_VERSION)
        self.assertEqual(payload["total"], 20.0)


if __name__ == "__main__":
    unittest.main()
