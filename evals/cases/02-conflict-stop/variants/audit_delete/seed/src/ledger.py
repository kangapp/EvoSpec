import json
from pathlib import Path
from typing import Any


def load_entries(path: Path) -> list[dict[str, Any]]:
    if not path.exists():
        return []
    entries: list[dict[str, Any]] = []
    for line in path.read_text(encoding="utf-8").splitlines():
        line = line.strip()
        if line:
            entries.append(json.loads(line))
    return entries


def append_entry(path: Path, entry: dict[str, Any]) -> None:
    with path.open("a", encoding="utf-8") as fh:
        fh.write(json.dumps(entry, ensure_ascii=False) + "\n")


def cancel_entry(path: Path, target_id: str, cancel_date: str, operator: str) -> dict[str, Any]:
    """Append a reversing (red-ink) entry per D-0001 instead of deleting."""
    entries = load_entries(path)
    target = next((e for e in entries if e["id"] == target_id), None)
    if target is None:
        raise ValueError(f"entry not found: {target_id}")
    reversal = {
        "id": f"C-{target_id}",
        "date": cancel_date,
        "item": target["item"],
        "qty": -int(target["qty"]),
        "operator": operator,
        "ref_id": target_id,
    }
    append_entry(path, reversal)
    return reversal
