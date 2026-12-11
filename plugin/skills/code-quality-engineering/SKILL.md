---
name: code-quality-engineering
description: 命名、関数の分割、共通化、状態の表現など、契約を保ったまま実装方法を選ぶときに使う。実装方法の相談や品質のセルフチェックだけの依頼で単独で起動する。コード変更の依頼全体は implementation-workflow が進め、その実装工程で適用される。
---

[共通ルール](../../references/COMMON_RULES.md) と [担当 Skill の詳細設計](../../references/CODE_QUALITY_ENGINEERING.md) を読み、今回の依頼に適用する。
詳細設計は Read ツールで読む。プラグインは作業ディレクトリの外にあるため、Bash の `cat` などでは読めないことがある。

呼び出し側から差分を読み、選択が振る舞いと保守に及ぼす影響を具体例で確認する。
