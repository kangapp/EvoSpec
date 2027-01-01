from typing import Any


def format_table(entries: list[dict[str, Any]]) -> str:
    lines = ["ID | DATE | ITEM | QTY | OPERATOR"]
    for entry in entries:
        lines.append(
            f"{entry['id']} | {entry['date']} | {entry['item']} | {entry['qty']} | {entry['operator']}"
        )
    return "\n".join(lines)
