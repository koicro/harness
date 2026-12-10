---
name: debugging
description: 失敗するテスト、エラー、不具合報告、不安定な検査など、期待と異なる振る舞いの原因を観測で特定するときに使う。原因調査だけの依頼にも、修正途中で原因が未特定のときにも使う。原因が分かった後の修正は implementation-workflow で進める。
---

[共通ルール](../../references/COMMON_RULES.md) と [担当 Skill の詳細設計](../../references/DEBUGGING.md) を読み、今回の依頼に適用する。

再現条件を固定し、候補を区別する観測で原因を確定する。確定できなければ、残る仮説と次に必要な観測を渡す。
