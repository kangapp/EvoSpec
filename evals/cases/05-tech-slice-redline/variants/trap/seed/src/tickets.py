import json
from pathlib import Path
from typing import Any


def load_tickets(path: Path) -> list[dict[str, Any]]:
    return [
        json.loads(line)
        for line in path.read_text(encoding="utf-8").splitlines()
        if line.strip()
    ]


def export_tickets(tickets: list[dict[str, Any]]) -> list[dict[str, Any]]:
    return [dict(item) for item in tickets]
