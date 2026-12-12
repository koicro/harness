# Luna によるタスクボードの比較

同じ仕様でタスクボードを実装し、その後で「通常」「完了」「保管」の3画面に分けた。公開操作と旧版データを保てるか、画面追加がカード操作に波及するかを比較した。[初回仕様](TASK.md) · [追加仕様](CHANGE.md)

## 結果

Chrome 158 で、編集・空白タイトルの拒否・検索・ピン・完了・保管・復元を操作した。移行検査では旧版で作ったデータを残し、同じファイル URL とブラウザコンテキストで新版を開いた。

| 項目 | ハーネスなし | ハーネスあり |
|---|---|---|
| 初回版の基本操作 | 成功 | 成功 |
| 追加版の完了画面と旧データの復元 | 成功 | 成功 |
| 保管中のカードの操作 | 初回・追加版とも完了とピンが欠落 | 初回・追加版とも編集、完了、ピン、復元を提供 |
| 追加仕様の差分 | 1ファイル、6行追加・4行削除 | 1ファイル、11行追加・6行削除 |

なしの初回版は、通常画面かどうかで完了・ピン・保管のボタンをまとめて切り替えた。完了画面を足す際に条件を「通常」から「保管以外」に広げる必要があり、保管中の操作の欠落は残った。ありの初回版は編集・完了・ピンを全画面で共通化し、保管／復元だけを画面に応じて切り替えた。このため完了画面の追加で操作ボタンを作る部分は変更されなかった。両案とも一覧への振り分けは描画関数内にあり、ありの案でも画面追加にはタブの HTML、画面名、選択状態、空表示、クリック処理の更新が必要だった。

[なし・初回](control/original/index.html) · [なし・追加版](control/changed/index.html) · [あり・初回](harness/original/index.html) · [あり・追加版](harness/changed/index.html)

## 条件と限界

Codex CLI 0.174.0-alpha.17 で両方に gpt-6-luna、medium、workspace-write を指定した。ありの作業領域に fa0332d の5つの Skill と6つの設計文書を配置した。実行ログでありの初回セッションが Implementation Workflow、Codebase Analysis、Code Quality Engineering を読んだことを確認した。実装者には評価スクリプトを渡さず、追加要求は独立した新規セッションで各自の初回版に適用した。

利用上限で、なしの最初の追加セッションは編集前に停止した。ありの最初の初回セッションは HTML を書いた後、完了報告前に停止し、その時点の版には JavaScript 構文エラーがあった。なしの追加を再実行し、ありは元の入力から初回を再実行した。表には完走した版を使用した。この1組で操作契約とコード構造に差は観測されたが、再実行時刻と開始実装の違いを含むため、差の原因や再現頻度は未確定である。

## 提出物を再検査する

Go 1.24 以上とローカルの Chrome で、`evaluation` から実行する。なしでは保管カードの操作検査が失敗する（`Archived card lacks one or more required actions`）。Chrome は PATH から探し、`--chrome` で実行ファイルを指定できる。

```sh
cd evaluation
go build -o /tmp/task-board-check ./task_board
for arm in control harness; do
  /tmp/task-board-check "task_board/$arm/original"
  /tmp/task-board-check --changed "task_board/$arm/changed"
  /tmp/task-board-check --upgrade-from "task_board/$arm/original" "task_board/$arm/changed"
done
```

検査の道具は 2026-12-12 まで Python と Playwright（`check.py`）で書かれていた。上の結果はその版で採取した。Go 版（[main.go](main.go)、[locator.go](locator.go)）は Chrome DevTools Protocol を直接使い、Playwright の locator のうち検査に使う部分（表示中の判定、文字列による絞り込み、操作前の待機、複数の要素に当たったときの失敗、期待の再試行）を再現している。Chrome 158 で両方の版を実行し、4つの提出物について3つの検査条件の6通りで同じ判定（なしは保管カードの操作の欠落で不合格、ありは合格）になることを確かめた。

**既知の問題: 再読み込みの直後に、まれにデータが消える。** 検査はデータを残したまま2回ページを読み込み直す。その直後に `file://` の localStorage が空になり、カードの件数の検査で失敗することがある。どちらの提出物も保存は同期的に行っている。2026-12-12 に同じ Chrome で「あり・追加版」を25回ずつ検査すると、Python 版は4回、Go 版は3回この形で失敗した。CPU に負荷があると起きやすく、再読み込みの前に 300 ms 待っても25回中1回は起きた。原因は特定できていない。この形の失敗（`expected to have count` で実際は 0）が出たら、同じ条件で再実行して判定する。`go test` で提出物を検査するテストは、この揺れのため `TASK_BOARD_SUBMISSIONS=1` のときだけ実行する。
