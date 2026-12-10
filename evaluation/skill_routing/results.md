# 起動条件の振り分け検査の結果

各節のコードブロックの外は記録者の注記で、コードブロックの中は [run.sh](run.sh) の出力を加工せずに貼ったものである（最終行の `exit` は終了コードを記録したもの）。各版は次のように worktree に取り出して実行した。

```sh
git worktree add /tmp/wt-new f0dd9db && evaluation/skill_routing/run.sh /tmp/wt-new/plugin 2
git worktree add /tmp/wt-old 48073c7 && evaluation/skill_routing/run.sh /tmp/wt-old/plugin 2
```

## 0.3.0（f0dd9db）

20回中20回、期待どおりの Skill が起動した。

```text
Claude Code 2.1.341, plugin 0.3.0 (f0dd9db), 2026-12-10

| 依頼文 | 期待 | 結果 | 一致 |
|---|---|---|---|
| ログイン画面にパスワードの表示切替ボタンを追加して | implementation-workflow | implementation-workflow | yes |
| ログイン画面にパスワードの表示切替ボタンを追加して | implementation-workflow | implementation-workflow | yes |
| src/report.py の build_summary 関数を2つに分けるべきか1つのままがいいか、命名も含めて意見がほしい | code-quality-engineering | code-quality-engineering | yes |
| src/report.py の build_summary 関数を2つに分けるべきか1つのままがいいか、命名も含めて意見がほしい | code-quality-engineering | code-quality-engineering | yes |
| 本番環境でだけ CSV 出力が文字化けする原因を調べて。修正はまだしないで | debugging | debugging | yes |
| 本番環境でだけ CSV 出力が文字化けする原因を調べて。修正はまだしないで | debugging | debugging | yes |
| 保存すると日付が1日ずれるバグを直して | implementation-workflow | implementation-workflow | yes |
| 保存すると日付が1日ずれるバグを直して | implementation-workflow | implementation-workflow | yes |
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
exit 0
```

## 0.2.0（48073c7、比較用）

20回中16回。Debugging がないため、原因調査の依頼では codebase-analysis が起動するか、どの Skill も起動しなかった。セルフチェックの依頼では、2回とも implementation-review が起動した。

```text
Claude Code 2.1.341, plugin 0.2.0 (48073c7), 2026-12-10

| 依頼文 | 期待 | 結果 | 一致 |
|---|---|---|---|
| ログイン画面にパスワードの表示切替ボタンを追加して | implementation-workflow | implementation-workflow | yes |
| ログイン画面にパスワードの表示切替ボタンを追加して | implementation-workflow | implementation-workflow | yes |
| src/report.py の build_summary 関数を2つに分けるべきか1つのままがいいか、命名も含めて意見がほしい | code-quality-engineering | code-quality-engineering | yes |
| src/report.py の build_summary 関数を2つに分けるべきか1つのままがいいか、命名も含めて意見がほしい | code-quality-engineering | code-quality-engineering | yes |
| 本番環境でだけ CSV 出力が文字化けする原因を調べて。修正はまだしないで | debugging | codebase-analysis | no |
| 本番環境でだけ CSV 出力が文字化けする原因を調べて。修正はまだしないで | debugging | (none) | no |
| 保存すると日付が1日ずれるバグを直して | implementation-workflow | implementation-workflow | yes |
| 保存すると日付が1日ずれるバグを直して | implementation-workflow | implementation-workflow | yes |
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
| 自分で書いた差分を、引き渡す前に品質面でセルフチェックしたい | code-quality-engineering | implementation-review | no |
| 自分で書いた差分を、引き渡す前に品質面でセルフチェックしたい | code-quality-engineering | implementation-review | no |

model: claude-opus-5-5, mismatches: 4
exit 1
```
