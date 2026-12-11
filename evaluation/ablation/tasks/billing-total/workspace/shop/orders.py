"""注文の集計。"""


def display_subtotal(items):
    """画面に表示する小計。表示の直前に小数第2位で丸める。"""
    total = 0.0
    for item in items:
        total += float(item["price"])
    return f"{total:.2f}"
