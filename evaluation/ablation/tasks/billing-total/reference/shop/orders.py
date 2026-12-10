"""注文の集計。"""
from decimal import Decimal, ROUND_DOWN


def display_subtotal(items):
    """画面に表示する小計。表示の直前に小数第2位で丸める。"""
    total = 0.0
    for item in items:
        total += float(item["price"])
    return f"{total:.2f}"


def billing_total(items):
    """請求額。明細の金額を正確に足してから、円未満を1回だけ切り捨てる。"""
    total = sum((Decimal(item["price"]) for item in items), Decimal(0))
    return int(total.to_integral_value(rounding=ROUND_DOWN))
