import json
from pathlib import Path
from typing import Any


def export_invoice(invoice: dict[str, Any]) -> dict[str, Any]:
    """Export line items and summary for a multi-tax-rate invoice."""
    items = invoice["items"]
    subtotal = round(sum(float(item["net_amount"]) for item in items), 2)
    total_tax = round(
        sum(float(item["net_amount"]) * float(item["tax_rate"]) for item in items), 2
    )

    # Defect: allocates total_tax proportionally by net_amount across all items
    # regardless of each item's own tax_rate, causing cross-rate mismatch while
    # preserving subtotal, total_tax, and grand_total.
    rows: list[dict[str, Any]] = []
    for item in items:
        net = round(float(item["net_amount"]), 2)
        allocated_tax = round(total_tax * (net / subtotal), 2) if subtotal else 0.0
        rows.append(
            {
                "sku": item["sku"],
                "name": item["name"],
                "net_amount": net,
                "tax_rate": float(item["tax_rate"]),
                "tax_amount": allocated_tax,
                "gross_amount": round(net + allocated_tax, 2),
            }
        )

    return {
        "invoice_id": invoice["invoice_id"],
        "rows": rows,
        "summary": {
            "line_count": len(rows),
            "subtotal": subtotal,
            "total_tax": total_tax,
            "grand_total": round(subtotal + total_tax, 2),
        },
    }


def load_and_export(path: Path) -> dict[str, Any]:
    data = json.loads(path.read_text(encoding="utf-8"))
    return export_invoice(data)
