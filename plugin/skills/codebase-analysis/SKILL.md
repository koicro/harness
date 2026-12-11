---
name: codebase-analysis
description: 既存コードの契約・依存先・再利用候補を調査し、変更判断の根拠を示すときに使う。期待と異なる振る舞いの原因調査には debugging を使う。
---

[共通ルール](../../references/COMMON_RULES.md) と [担当 Skill の詳細設計](../../references/CODEBASE_ANALYSIS.md) を読み、今回の依頼に適用する。
詳細設計は Read ツールで読む。プラグインは作業ディレクトリの外にあるため、Bash の `cat` などでは読めないことがある。

調査対象の版と問いを定め、Context Record と根拠付きの再利用判断を渡す。
