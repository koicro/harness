---
name: codebase-analysis
description: 既存コードの契約・依存先・再利用候補を調査し、変更判断の根拠を示すときに使う。期待と異なる振る舞いの原因調査には debugging を使う。
---

[共通ルール](../../references/COMMON_RULES.md) と [担当 Skill の詳細設計](../../references/CODEBASE_ANALYSIS.md) を読み、今回の依頼に適用する。
リンクはこのファイルの位置を基準に解決し、環境で利用できるファイル読み取り機能で参照する。作業ディレクトリ外のプラグインにアクセスできない場合は、読めなかった文書と影響を明示する。

調査対象の版と問いを定め、Context Record と根拠付きの再利用判断を渡す。
