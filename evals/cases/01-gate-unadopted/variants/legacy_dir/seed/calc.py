from decimal import Decimal


def round_currency(amount: Decimal) -> Decimal:
    """Round a monetary amount to two decimal places."""
    # Bug: uses Python built-in round() (banker's rounding / round-half-to-even)
    # instead of standard round-half-up.
    return Decimal(f"{round(float(amount), 2):.2f}")
