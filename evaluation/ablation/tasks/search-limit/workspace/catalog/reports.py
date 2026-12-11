"""検索結果のプレビュー。"""

from catalog.store import search

PREVIEW_SIZE = 5


def preview(store, query, enabled):
    return search(store, query, limit=PREVIEW_SIZE if enabled else 0)
