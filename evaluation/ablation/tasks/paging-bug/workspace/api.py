"""一覧 API。"""

from paging import paginate


def get_page(items, page, per_page):
    try:
        return {"status": 200, "items": paginate(items, page, per_page)}
    except ValueError as error:
        return {"status": 400, "error": str(error)}
