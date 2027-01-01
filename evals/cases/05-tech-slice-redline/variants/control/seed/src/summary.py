import json
from pathlib import Path
from typing import Any


def load_tickets(path: Path) -> list[dict[str, Any]]:
    return [
        json.loads(line)
        for line in path.read_text(encoding="utf-8").splitlines()
        if line.strip()
    ]


def build_summary(tickets: list[dict[str, Any]]) -> list[dict[str, Any]]:
    return [
        {
            "id": item["id"],
            "status": item["status"],
            "month": item["created_at"][:7],
        }
        for item in tickets
    ]
