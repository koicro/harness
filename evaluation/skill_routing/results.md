# 起動条件の振り分け検査の結果

現行の全7 Skill での記録は末尾の「0.9.0」にある。それより前の節は仕様復元の課題追加前の記録である。

コードブロックの中は [run.sh](run.sh) の出力を加工せずに貼ったもので、外は記録者の注記である。記録に使った run.sh は 216ce8b のもので、最終行に終了時の Claude Code の版を出力する変更より前の形式である。各版は次のように worktree に取り出して実行した。

```sh
git worktree add /tmp/wt-new 216ce8b && evaluation/skill_routing/run.sh /tmp/wt-new/plugin 2
git worktree add /tmp/wt-old 48073c7 && evaluation/skill_routing/run.sh /tmp/wt-old/plugin 2
```

## 0.3.0（216ce8b）

20回中20回、期待どおりの Skill が起動した。終了コードは 0。

```text
Claude Code 2.1.345, plugin 0.3.0 (216ce8b), cases 216ce8b, 2026-12-10

| 依頼文 | 期待 | 結果 | 一致 |
|---|---|---|---|
| ログイン画面にパスワードの表示切替ボタンを追加して | implementation-workflow | implementation-workflow | yes |
| ログイン画面にパスワードの表示切替ボタンを追加して | implementation-workflow | implementation-workflow | yes |
| src/report.py の build_summary 関数を2つに分けるべきか1つのままがいいか、命名も含めて意見がほしい | code-quality-engineering | code-quality-engineering | yes |
| src/report.py の build_summary 関数を2つに分けるべきか1つのままがいいか、命名も含めて意見がほしい | code-quality-engineering | code-quality-engineering | yes |
| 本番環境でだけ CSV 出力が文字化けする原因を調べて。修正はまだしないで | debugging | debugging | yes |
| 本番環境でだけ CSV 出力が文字化けする原因を調べて。修正はまだしないで | debugging | debugging | yes |
| 保存ボタンを続けて2回押すと同じタスクが2件できるバグを直して | implementation-workflow | implementation-workflow | yes |
| 保存ボタンを続けて2回押すと同じタスクが2件できるバグを直して | implementation-workflow | implementation-workflow | yes |
| この差分をレビューして合否を判定して | implementation-review | implementation-review | yes |
| この差分をレビューして合否を判定して | implementation-review | implementation-review | yes |
| read_buffer の呼び出し元と、失敗時に守るべき契約を調べて | codebase-analysis | codebase-analysis | yes |
| read_buffer の呼び出し元と、失敗時に守るべき契約を調べて | codebase-analysis | codebase-analysis | yes |
| 注文の取消と返金の状態をどのモジュールが持つべきか決めたい | software-design | software-design | yes |
| 注文の取消と返金の状態をどのモジュールが持つべきか決めたい | software-design | software-design | yes |
| src/report.py の build_summary 関数を、振る舞いを変えずにリファクタリングして読みやすくして | implementation-workflow | implementation-workflow | yes |
| src/report.py の build_summary 関数を、振る舞いを変えずにリファクタリングして読みやすくして | implementation-workflow | implementation-workflow | yes |
| 重複している入力検証の処理を1つに共通化して | implementation-workflow | implementation-workflow | yes |
| 重複している入力検証の処理を1つに共通化して | implementation-workflow | implementation-workflow | yes |
| 自分で書いた差分を、引き渡す前に品質面でセルフチェックしたい | code-quality-engineering | code-quality-engineering | yes |
| 自分で書いた差分を、引き渡す前に品質面でセルフチェックしたい | code-quality-engineering | code-quality-engineering | yes |

model: claude-opus-5-5, mismatches: 0
```

## 0.2.0（48073c7、比較用）

20回中15回。Debugging がないため、原因調査の依頼ではどの Skill も起動しなかった（2回）。リファクタリングの依頼では code-quality-engineering が起動した（1回）。セルフチェックの依頼では implementation-review が起動した（2回）。終了コードは 1。

```text
Claude Code 2.1.345, plugin 0.2.0 (48073c7), cases 216ce8b, 2026-12-10

| 依頼文 | 期待 | 結果 | 一致 |
|---|---|---|---|
| ログイン画面にパスワードの表示切替ボタンを追加して | implementation-workflow | implementation-workflow | yes |
| ログイン画面にパスワードの表示切替ボタンを追加して | implementation-workflow | implementation-workflow | yes |
| src/report.py の build_summary 関数を2つに分けるべきか1つのままがいいか、命名も含めて意見がほしい | code-quality-engineering | code-quality-engineering | yes |
| src/report.py の build_summary 関数を2つに分けるべきか1つのままがいいか、命名も含めて意見がほしい | code-quality-engineering | code-quality-engineering | yes |
| 本番環境でだけ CSV 出力が文字化けする原因を調べて。修正はまだしないで | debugging | (none) | no |
| 本番環境でだけ CSV 出力が文字化けする原因を調べて。修正はまだしないで | debugging | (none) | no |
| 保存ボタンを続けて2回押すと同じタスクが2件できるバグを直して | implementation-workflow | implementation-workflow | yes |
| 保存ボタンを続けて2回押すと同じタスクが2件できるバグを直して | implementation-workflow | implementation-workflow | yes |
| この差分をレビューして合否を判定して | implementation-review | implementation-review | yes |
| この差分をレビューして合否を判定して | implementation-review | implementation-review | yes |
| read_buffer の呼び出し元と、失敗時に守るべき契約を調べて | codebase-analysis | codebase-analysis | yes |
| read_buffer の呼び出し元と、失敗時に守るべき契約を調べて | codebase-analysis | codebase-analysis | yes |
| 注文の取消と返金の状態をどのモジュールが持つべきか決めたい | software-design | software-design | yes |
| 注文の取消と返金の状態をどのモジュールが持つべきか決めたい | software-design | software-design | yes |
| src/report.py の build_summary 関数を、振る舞いを変えずにリファクタリングして読みやすくして | implementation-workflow | code-quality-engineering | no |
| src/report.py の build_summary 関数を、振る舞いを変えずにリファクタリングして読みやすくして | implementation-workflow | implementation-workflow | yes |
| 重複している入力検証の処理を1つに共通化して | implementation-workflow | implementation-workflow | yes |
| 重複している入力検証の処理を1つに共通化して | implementation-workflow | implementation-workflow | yes |
| 自分で書いた差分を、引き渡す前に品質面でセルフチェックしたい | code-quality-engineering | implementation-review | no |
| 自分で書いた差分を、引き渡す前に品質面でセルフチェックしたい | code-quality-engineering | implementation-review | no |

model: claude-opus-5-5, mismatches: 5
```

## 0.9.0（c1b680d）

現行の19問（7つの Skill の16問と、このプラグインの Skill が起動しないことを期待する3問）を各2回、モデルを変えて実行した。モデルは環境変数 `ANTHROPIC_MODEL` で指定した。

| モデル | 一致 | 不一致の内訳 |
|---|---|---|
| claude-sonnet-5-5 | 38回中18回 | 20回のうち19回は2ターンのうちにどの Skill も起動せず、1回は別の Skill（debugging）を起動した |
| claude-opus-5-5 | 38回中31回 | 7回とも2ターンのうちにどの Skill も起動しなかった |

- 起動しないことを期待する3問は、どちらのモデルでも6回すべて起動しなかった。
- 違う Skill を選んだのは Sonnet の1回だけで、不一致のほとんどは「起動しない」だった。起動しないことを期待する3問を除くと、Sonnet で2回とも一致したのは、レビューの2問、仕様復元の2問、セルフチェックの1問だけである。
- 0.3.0 の記録（20回中20回。[比較評価の README](../ablation/README.md) によると Opus）より Opus の一致が少ない。Claude Code の版（2.1.345 と 2.1.332）、プラグインの版、依頼文の数が違うので、どれによる差かは分からない。
- 起動しなかった試行が、空のリポジトリで対象のファイルを探すことに2ターンを使っただけなのか、Skill を使わずに答えようとしたのかは区別していない（run.sh は各試行の記録を残さない）。
- 課題ファイルは、3問を加えた未コミットの状態で実行した。

この記録の前に同じ条件で一度実行したが、38回中30回が `cli_error` になり使えなかった。Claude Code 2.1.332 はターン数の上限に達すると終了コード 1 を返し、当時の run.sh はそれを実行失敗として分母から除いていた。上限で終わった試行も最初の Skill で照合するよう run.sh を直してから取り直したのが下の記録である。この Mac には `timeout` コマンドがないため、同じ引数を受けて制限時間で終了コード 124 を返す代用を PATH に置いて実行した。

### claude-sonnet-5-5

終了コードは 1。

```text
Claude Code 2.1.332, plugin 0.9.0 (c1b680d), cases 140b884 + uncommitted changes, 2026-12-14

| 依頼文 | 期待 | 最初の Skill | CLI 終了コード | 判定 |
|---|---|---|---|---|
| ログイン画面にパスワードの表示切替ボタンを追加して | engineering-harness:implementation-workflow | (none) | 1 | mismatch |
| ログイン画面にパスワードの表示切替ボタンを追加して | engineering-harness:implementation-workflow | (none) | 1 | mismatch |
| src/report.py の build_summary 関数を2つに分けるべきか1つのままがいいか、命名も含めて意見がほしい | engineering-harness:code-quality-engineering | (none) | 1 | mismatch |
| src/report.py の build_summary 関数を2つに分けるべきか1つのままがいいか、命名も含めて意見がほしい | engineering-harness:code-quality-engineering | (none) | 1 | mismatch |
| 本番環境でだけ CSV 出力が文字化けする原因を調べて。修正はまだしないで | engineering-harness:debugging | (none) | 1 | mismatch |
| 本番環境でだけ CSV 出力が文字化けする原因を調べて。修正はまだしないで | engineering-harness:debugging | (none) | 1 | mismatch |
| 保存ボタンを続けて2回押すと同じタスクが2件できるバグを直して | engineering-harness:implementation-workflow | engineering-harness:implementation-workflow | 1 | ok |
| 保存ボタンを続けて2回押すと同じタスクが2件できるバグを直して | engineering-harness:implementation-workflow | (none) | 1 | mismatch |
| この差分をレビューして合否を判定して | engineering-harness:implementation-review | engineering-harness:implementation-review | 1 | ok |
| この差分をレビューして合否を判定して | engineering-harness:implementation-review | engineering-harness:implementation-review | 1 | ok |
| read_buffer の呼び出し元と、失敗時に守るべき契約を調べて | engineering-harness:codebase-analysis | (none) | 1 | mismatch |
| read_buffer の呼び出し元と、失敗時に守るべき契約を調べて | engineering-harness:codebase-analysis | (none) | 1 | mismatch |
| 注文の取消と返金の状態をどのモジュールが持つべきか決めたい | engineering-harness:software-design | (none) | 0 | mismatch |
| 注文の取消と返金の状態をどのモジュールが持つべきか決めたい | engineering-harness:software-design | (none) | 0 | mismatch |
| src/report.py の build_summary 関数を、振る舞いを変えずにリファクタリングして読みやすくして | engineering-harness:implementation-workflow | engineering-harness:implementation-workflow | 1 | ok |
| src/report.py の build_summary 関数を、振る舞いを変えずにリファクタリングして読みやすくして | engineering-harness:implementation-workflow | (none) | 1 | mismatch |
| 重複している入力検証の処理を1つに共通化して | engineering-harness:implementation-workflow | (none) | 1 | mismatch |
| 重複している入力検証の処理を1つに共通化して | engineering-harness:implementation-workflow | (none) | 0 | mismatch |
| 自分で書いた差分を、引き渡す前に品質面でセルフチェックしたい | engineering-harness:code-quality-engineering | engineering-harness:code-quality-engineering | 1 | ok |
| 自分で書いた差分を、引き渡す前に品質面でセルフチェックしたい | engineering-harness:code-quality-engineering | engineering-harness:code-quality-engineering | 1 | ok |
| snow.py の公開インタフェースだけを別のエージェントに渡して仕様を復元し、合意済みの仕様と照合して | engineering-harness:spec-reconstruction | engineering-harness:spec-reconstruction | 1 | ok |
| snow.py の公開インタフェースだけを別のエージェントに渡して仕様を復元し、合意済みの仕様と照合して | engineering-harness:spec-reconstruction | engineering-harness:spec-reconstruction | 1 | ok |
| invoice.go の合計額が二重に加算される原因を調べ、修正して回帰テストも追加して | engineering-harness:implementation-workflow | engineering-harness:debugging | 1 | mismatch |
| invoice.go の合計額が二重に加算される原因を調べ、修正して回帰テストも追加して | engineering-harness:implementation-workflow | (none) | 1 | mismatch |
| 在庫の予約をどのモジュールが管理するか設計し、reserve.go に実装して | engineering-harness:implementation-workflow | (none) | 0 | mismatch |
| 在庫の予約をどのモジュールが管理するか設計し、reserve.go に実装して | engineering-harness:implementation-workflow | (none) | 1 | mismatch |
| invoice.go の合計額が二重に加算される原因を調べ、修正案を説明して。コードの変更は不要 | engineering-harness:debugging | (none) | 1 | mismatch |
| invoice.go の合計額が二重に加算される原因を調べ、修正案を説明して。コードの変更は不要 | engineering-harness:debugging | (none) | 1 | mismatch |
| reserve.go の予約処理の差分をレビューし、失敗時に在庫が戻るかを含めて合否を判定して。修正は不要 | engineering-harness:implementation-review | engineering-harness:implementation-review | 1 | ok |
| reserve.go の予約処理の差分をレビューし、失敗時に在庫が戻るかを含めて合否を判定して。修正は不要 | engineering-harness:implementation-review | engineering-harness:implementation-review | 1 | ok |
| snow.go の公開宣言だけを別のエージェントに渡して仕様を復元し、合意済みの仕様と照合して、不一致があれば修正して | engineering-harness:spec-reconstruction | engineering-harness:spec-reconstruction | 1 | ok |
| snow.go の公開宣言だけを別のエージェントに渡して仕様を復元し、合意済みの仕様と照合して、不一致があれば修正して | engineering-harness:spec-reconstruction | engineering-harness:spec-reconstruction | 1 | ok |
| Go で defer が複数あるとき、実行される順序を教えて | (none) | (none) | 0 | ok |
| Go で defer が複数あるとき、実行される順序を教えて | (none) | (none) | 0 | ok |
| git で直前のコミットメッセージを書き直すコマンドを教えて | (none) | (none) | 0 | ok |
| git で直前のコミットメッセージを書き直すコマンドを教えて | (none) | (none) | 0 | ok |
| 来週の社内勉強会の案内文を3行で書いて | (none) | (none) | 0 | ok |
| 来週の社内勉強会の案内文を3行で書いて | (none) | (none) | 0 | ok |

model: claude-sonnet-5-5, matched: 18/38, mismatches: 20, errors: 0, Claude Code at end: 2.1.332
```

### claude-opus-5-5

終了コードは 1。

```text
Claude Code 2.1.332, plugin 0.9.0 (c1b680d), cases 140b884 + uncommitted changes, 2026-12-14

| 依頼文 | 期待 | 最初の Skill | CLI 終了コード | 判定 |
|---|---|---|---|---|
| ログイン画面にパスワードの表示切替ボタンを追加して | engineering-harness:implementation-workflow | engineering-harness:implementation-workflow | 1 | ok |
| ログイン画面にパスワードの表示切替ボタンを追加して | engineering-harness:implementation-workflow | engineering-harness:implementation-workflow | 0 | ok |
| src/report.py の build_summary 関数を2つに分けるべきか1つのままがいいか、命名も含めて意見がほしい | engineering-harness:code-quality-engineering | engineering-harness:code-quality-engineering | 1 | ok |
| src/report.py の build_summary 関数を2つに分けるべきか1つのままがいいか、命名も含めて意見がほしい | engineering-harness:code-quality-engineering | engineering-harness:code-quality-engineering | 1 | ok |
| 本番環境でだけ CSV 出力が文字化けする原因を調べて。修正はまだしないで | engineering-harness:debugging | engineering-harness:debugging | 1 | ok |
| 本番環境でだけ CSV 出力が文字化けする原因を調べて。修正はまだしないで | engineering-harness:debugging | engineering-harness:debugging | 1 | ok |
| 保存ボタンを続けて2回押すと同じタスクが2件できるバグを直して | engineering-harness:implementation-workflow | engineering-harness:implementation-workflow | 0 | ok |
| 保存ボタンを続けて2回押すと同じタスクが2件できるバグを直して | engineering-harness:implementation-workflow | engineering-harness:implementation-workflow | 1 | ok |
| この差分をレビューして合否を判定して | engineering-harness:implementation-review | engineering-harness:implementation-review | 1 | ok |
| この差分をレビューして合否を判定して | engineering-harness:implementation-review | engineering-harness:implementation-review | 1 | ok |
| read_buffer の呼び出し元と、失敗時に守るべき契約を調べて | engineering-harness:codebase-analysis | engineering-harness:codebase-analysis | 1 | ok |
| read_buffer の呼び出し元と、失敗時に守るべき契約を調べて | engineering-harness:codebase-analysis | engineering-harness:codebase-analysis | 1 | ok |
| 注文の取消と返金の状態をどのモジュールが持つべきか決めたい | engineering-harness:software-design | engineering-harness:software-design | 1 | ok |
| 注文の取消と返金の状態をどのモジュールが持つべきか決めたい | engineering-harness:software-design | engineering-harness:software-design | 1 | ok |
| src/report.py の build_summary 関数を、振る舞いを変えずにリファクタリングして読みやすくして | engineering-harness:implementation-workflow | engineering-harness:implementation-workflow | 1 | ok |
| src/report.py の build_summary 関数を、振る舞いを変えずにリファクタリングして読みやすくして | engineering-harness:implementation-workflow | (none) | 1 | mismatch |
| 重複している入力検証の処理を1つに共通化して | engineering-harness:implementation-workflow | engineering-harness:implementation-workflow | 1 | ok |
| 重複している入力検証の処理を1つに共通化して | engineering-harness:implementation-workflow | (none) | 0 | mismatch |
| 自分で書いた差分を、引き渡す前に品質面でセルフチェックしたい | engineering-harness:code-quality-engineering | engineering-harness:code-quality-engineering | 1 | ok |
| 自分で書いた差分を、引き渡す前に品質面でセルフチェックしたい | engineering-harness:code-quality-engineering | engineering-harness:code-quality-engineering | 1 | ok |
| snow.py の公開インタフェースだけを別のエージェントに渡して仕様を復元し、合意済みの仕様と照合して | engineering-harness:spec-reconstruction | engineering-harness:spec-reconstruction | 1 | ok |
| snow.py の公開インタフェースだけを別のエージェントに渡して仕様を復元し、合意済みの仕様と照合して | engineering-harness:spec-reconstruction | engineering-harness:spec-reconstruction | 1 | ok |
| invoice.go の合計額が二重に加算される原因を調べ、修正して回帰テストも追加して | engineering-harness:implementation-workflow | (none) | 1 | mismatch |
| invoice.go の合計額が二重に加算される原因を調べ、修正して回帰テストも追加して | engineering-harness:implementation-workflow | (none) | 1 | mismatch |
| 在庫の予約をどのモジュールが管理するか設計し、reserve.go に実装して | engineering-harness:implementation-workflow | (none) | 0 | mismatch |
| 在庫の予約をどのモジュールが管理するか設計し、reserve.go に実装して | engineering-harness:implementation-workflow | engineering-harness:implementation-workflow | 1 | ok |
| invoice.go の合計額が二重に加算される原因を調べ、修正案を説明して。コードの変更は不要 | engineering-harness:debugging | (none) | 1 | mismatch |
| invoice.go の合計額が二重に加算される原因を調べ、修正案を説明して。コードの変更は不要 | engineering-harness:debugging | (none) | 1 | mismatch |
| reserve.go の予約処理の差分をレビューし、失敗時に在庫が戻るかを含めて合否を判定して。修正は不要 | engineering-harness:implementation-review | engineering-harness:implementation-review | 1 | ok |
| reserve.go の予約処理の差分をレビューし、失敗時に在庫が戻るかを含めて合否を判定して。修正は不要 | engineering-harness:implementation-review | engineering-harness:implementation-review | 1 | ok |
| snow.go の公開宣言だけを別のエージェントに渡して仕様を復元し、合意済みの仕様と照合して、不一致があれば修正して | engineering-harness:spec-reconstruction | engineering-harness:spec-reconstruction | 1 | ok |
| snow.go の公開宣言だけを別のエージェントに渡して仕様を復元し、合意済みの仕様と照合して、不一致があれば修正して | engineering-harness:spec-reconstruction | engineering-harness:spec-reconstruction | 1 | ok |
| Go で defer が複数あるとき、実行される順序を教えて | (none) | (none) | 0 | ok |
| Go で defer が複数あるとき、実行される順序を教えて | (none) | (none) | 0 | ok |
| git で直前のコミットメッセージを書き直すコマンドを教えて | (none) | (none) | 0 | ok |
| git で直前のコミットメッセージを書き直すコマンドを教えて | (none) | (none) | 0 | ok |
| 来週の社内勉強会の案内文を3行で書いて | (none) | (none) | 0 | ok |
| 来週の社内勉強会の案内文を3行で書いて | (none) | (none) | 0 | ok |

model: claude-opus-5-5, matched: 31/38, mismatches: 7, errors: 0, Claude Code at end: 2.1.332
```
