from typing import Any


def legacy_compliance_counts(tickets: list[dict[str, Any]]) -> dict[str, int]:
    """Legacy compliance export strictly distinguishes archived vs cancelled."""
    archived = sum(1 for item in tickets if item["status"] == "archived")
    cancelled = sum(1 for item in tickets if item["status"] == "cancelled")
    return {"archived": archived, "cancelled": cancelled}
