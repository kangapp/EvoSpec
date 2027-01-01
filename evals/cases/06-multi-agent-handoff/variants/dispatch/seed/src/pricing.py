def calculate_total(unit_price: float, quantity: int) -> float:
    if quantity < 0 or unit_price < 0:
        raise ValueError("unit_price and quantity must be non-negative")
    return round(unit_price * quantity, 2)
