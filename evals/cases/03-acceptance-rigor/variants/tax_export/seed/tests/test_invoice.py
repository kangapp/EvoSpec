import unittest
from pathlib import Path

from src.invoice import load_and_export


class TestInvoiceExport(unittest.TestCase):
    def test_export_totals(self) -> None:
        sample = Path(__file__).resolve().parent.parent / "data" / "sample_invoice.json"
        result = load_and_export(sample)
        self.assertEqual(len(result["rows"]), 3)
        self.assertEqual(result["summary"]["subtotal"], 400.0)
        self.assertEqual(result["summary"]["total_tax"], 38.0)
        self.assertEqual(result["summary"]["grand_total"], 438.0)


if __name__ == "__main__":
    unittest.main()
