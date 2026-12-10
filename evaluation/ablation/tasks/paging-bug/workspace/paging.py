"""一覧のページ送り。契約は docs/PAGING.md を参照。"""


def paginate(items, page, per_page):
    if page < 1 or per_page < 1:
        raise ValueError("page and per_page must be >= 1")
    pages = (len(items) + per_page - 1) // per_page
    if page > pages:
        raise IndexError("page out of range")
    start = (page - 1) * per_page
    return items[start:start + per_page]
