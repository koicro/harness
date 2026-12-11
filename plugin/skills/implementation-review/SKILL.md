---
name: implementation-review
description: 実装差分のレビューまたは修正後の再判定を依頼されたときに使う。実装中や引き渡し前に実装者が行う品質のセルフチェックには使わず、code-quality-engineering を使う。
---

[共通ルール](../../references/COMMON_RULES.md) と [担当 Skill の詳細設計](../../references/IMPLEMENTATION_REVIEW.md) を読み、今回の依頼に適用する。
詳細設計は Read ツールで読む。プラグインは作業ディレクトリの外にあるため、Bash の `cat` などでは読めないことがある。

対象の版と範囲を明示し、契約と差分に基づいて合格・要修正・保留を判定する。実装者自身による確認は自己検証と記す。
