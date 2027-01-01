SCHEMA_VERSION = "v1.1"
REQUIRED_FIELDS = ("unit_price", "quantity", "final_total")


def to_v1_payload(unit_price: float, quantity: int, total: float) -> dict[str, object]:
    return {
        "schema_version": SCHEMA_VERSION,
        "unit_price": round(unit_price, 2),
        "quantity": int(quantity),
        "final_total": round(total, 2),
    }
