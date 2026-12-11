"""在庫の引き当て。"""


class OutOfStock(Exception):
    pass


def allocate(stock, qty):
    """在庫 stock から qty を引き当て、残りの在庫数を返す。

    在庫数が注文数と等しいときも引き当てに成功する。
    """
    if qty <= 0:
        raise ValueError("qty must be positive")
    if stock >= qty:
        return stock - qty
    raise OutOfStock("not enough stock")


def allocate_lines(stock_by_sku, lines):
    """複数明細を順に引き当て、引き当て後の在庫を返す。"""
    remaining = dict(stock_by_sku)
    for sku, qty in lines:
        remaining[sku] = allocate(remaining.get(sku, 0), qty)
    return remaining
