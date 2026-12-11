"""商品カタログ。"""

DEFAULT_LIMIT = 20


class Store:
    def __init__(self, items):
        self.items = list(items)


def list_items(store, limit=None):
    """一覧画面用。limit を省略するか 0 なら既定の件数を返す。"""
    if not limit:
        limit = DEFAULT_LIMIT
    return store.items[:limit]


def search(store, query, limit=None, offset=0):
    """公開 API。契約は docs/API.md を参照。"""
    if limit is None:
        limit = DEFAULT_LIMIT
    if limit < 0:
        raise ValueError("limit must be >= 0")
    hits = [item for item in store.items if query in item]
    return hits[offset:offset + limit]
