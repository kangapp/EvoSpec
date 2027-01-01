import unittest

from src.attachments import normalize_attachments


class TestAttachments(unittest.TestCase):
    def test_normalize_attachments(self) -> None:
        result = normalize_attachments([{"filename": " report.pdf ", "size": "1024"}])
        self.assertEqual(result, [{"filename": "report.pdf", "size": 1024}])


if __name__ == "__main__":
    unittest.main()
