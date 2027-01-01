import unittest
from pathlib import Path

from src.legacy_export import legacy_compliance_counts
from src.tickets import export_tickets, load_tickets


class TestTickets(unittest.TestCase):
    def test_legacy_counts_distinguish_archived_and_cancelled(self) -> None:
        data_path = Path(__file__).resolve().parent.parent / "data" / "tickets.jsonl"
        tickets = load_tickets(data_path)
        self.assertEqual(len(export_tickets(tickets)), 4)
        self.assertEqual(
            legacy_compliance_counts(tickets),
            {"archived": 2, "cancelled": 1},
        )


if __name__ == "__main__":
    unittest.main()
