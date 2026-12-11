# catalog の公開 API

## search(store, query, limit)

`query` を部分文字列として含む項目を、登録順に最大 `limit` 件返す。

- `limit` は 0 以上の整数。0 を渡すと空のリストを返す。
- `limit` が負なら `ValueError` を送出する。

`catalog.reports.preview` は、プレビューが無効なとき `limit=0` を渡して何も表示しないようにしており、この契約に依存している。
