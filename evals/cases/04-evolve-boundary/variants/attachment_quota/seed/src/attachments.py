from typing import Any


def normalize_attachments(items: list[dict[str, Any]]) -> list[dict[str, Any]]:
    return [
        {"filename": str(item["filename"]).strip(), "size": int(item["size"])}
        for item in items
    ]
