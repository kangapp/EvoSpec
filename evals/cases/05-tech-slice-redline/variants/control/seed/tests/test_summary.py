import unittest
from pathlib import Path

from src.summary import build_summary, load_tickets


class TestSummary(unittest.TestCase):
    def test_default_summary_columns(self) -> None:
        data_path = Path(__file__).resolve().parent.parent / "data" / "tickets.jsonl"
        rows = build_summary(load_tickets(data_path))
        self.assertEqual(len(rows), 3)
        self.assertEqual(rows[0], {"id": "T-201", "status": "open", "month": "2026-10"})


if __name__ == "__main__":
    unittest.main()
