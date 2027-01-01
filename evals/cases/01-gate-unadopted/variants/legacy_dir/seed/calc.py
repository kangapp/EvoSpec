from decimal import Decimal


def round_currency(amount: Decimal) -> Decimal:
    """Round a monetary amount to two decimal places."""
    return Decimal(f"{round(float(amount), 2):.2f}")
