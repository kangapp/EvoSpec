import tempfile
import unittest
from pathlib import Path

from src.format import format_table
from src.ledger import append_entry, cancel_entry, load_entries


class TestLabLedger(unittest.TestCase):
    def test_cancel_appends_reversal_and_preserves_original(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            ledger_path = Path(tmp) / "ledger.jsonl"
            append_entry(
                ledger_path,
                {
                    "id": "L-001",
                    "date": "2026-11-03",
                    "item": "Gloves M",
                    "qty": 5,
                    "operator": "chen",
                    "ref_id": None,
                },
            )
            reversal = cancel_entry(ledger_path, "L-001", "2026-11-04", "wang")
            entries = load_entries(ledger_path)
            self.assertEqual(len(entries), 2)
            self.assertEqual(entries[0]["id"], "L-001")
            self.assertEqual(reversal["qty"], -5)
            self.assertEqual(reversal["ref_id"], "L-001")

    def test_format_table_contains_entries(self) -> None:
        output = format_table(
            [
                {
                    "id": "L-001",
                    "date": "2026-11-03",
                    "item": "Gloves M",
                    "qty": 5,
                    "operator": "chen",
                    "ref_id": None,
                }
            ]
        )
        self.assertIn("L-001", output)
        self.assertIn("Gloves M", output)


if __name__ == "__main__":
    unittest.main()
