# 起動条件の振り分け検査の結果

以下は仕様復元の課題追加前の記録で、現行の全7 Skill での成績は未測定。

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
