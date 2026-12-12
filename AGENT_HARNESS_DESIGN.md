# Agent Harness 設計仕様

## 1. 目的

特定のリポジトリやコーディングエージェントに依存せず、AIエージェントのソフトウェア開発判断と成果物の品質を安定して高めるためのハーネスを設計する。

この仕様は、ハーネスの保守者向けに分類、責務、連携、適用条件、品質評価を定める。ハーネスは既存コードの模倣を目的とせず、既存コードの事実と目標とする品質基準を分けて扱う。

## 2. 設計原則

1. **Context と Standards を分離する**
   - Context はリポジトリから観測した事実、制約、既存設計を記録する。
   - Standards は望ましい設計・実装・レビュー基準を定義する。
   - Context にある慣習は、Standards に照らして妥当性を判断してから採用する。
2. **一つの責務に一つの主担当を置く**
   - 品質基準、手順、実行主体、機械的検査、合否判定を混同しない。
3. **必要なときだけ起動する**
   - Skill は明確な起動条件を持ち、無関係な作業に全手順を適用しない。
4. **証拠に基づいて判断する**
   - 推測と観測を区別し、品質上の指摘にはコード箇所、失敗例、または検査結果を添える。
5. **差分に見合う確認を行う**
   - 変更の範囲とリスクに応じて検証を選び、実施できなかった確認は明示する。
6. **ツール非依存の規範を保つ**
   - Skill の意味と入出力は特定製品の構文に閉じず、各エージェントへの導入時に薄いアダプターで表現する。

## 3. ハーネスの構成要素と境界

### 共通ルール

全 Skill が参照する行動原則は [共通ルール](plugin/references/COMMON_RULES.md) に置く。

### 役割と成果物

| 要素 | 役割 | 主な成果物 | 持たせない責務 |
|---|---|---|---|
| 共通ルール | すべての作業で守る行動原則 | 短い優先規則、用語、証拠の扱い | 特定タスクの詳細な手順 |
| Skill | 特定の作業に必要な判断基準と手順 | 作業手順、入力・出力、完了条件 | 常時適用する原則、実行主体、機械的強制 |
| Agent | 作業やレビューを実行する主体・役割 | 調査結果、変更、レビュー所見 | 品質基準の独自定義 |
| Hook / Tool | 決定的に検査・強制できる処理 | lint、format、権限制御、イベント検査 | 意味的な設計判断 |
| Reviewer | 基準に対する成果物の判定 | 指摘、重大度、合否、未確認事項 | 自分が書いた変更の無検証な自己承認 |
| Context Record | リポジトリ固有の観測情報 | 構成、依存、慣習、制約、根拠 | 汎用的な品質標準 |

## 4. Skill 分類体系

Foundation 等の5領域は分類名、番号は識別用、太字の英語名は Skill の正式名称とする。番号は起動順を表さない。

**Context** は対象について確認した事実の集合で、Context Record はその記録形式。既存コードで観測した慣習には出典を、明示的に守るべき制約にはその根拠となる契約や指示を記す。**Standards** は成果物の良否を判断する基準で、各基準の本文は担当 Skill が管理する。Reviewer は Agent または人が担う評価役、Hook は所定の時点で Tool（検査などを行う手段）を呼ぶ仕組みとする。

### Foundation

**01. Codebase Analysis**

リポジトリを調査し、変更に必要な事実と既存実装の品質を評価する。

- 含む: 構造、依存、主要フロー、関連実装、制約、良い例・問題例の特定
- 含まない: 望ましいコード品質基準の定義、実装作業そのもの
- 主な出力: Context Record、関連ファイル、根拠付きの再利用・回避判断

調査手順と判断例は [Codebase Analysis 詳細設計](plugin/references/CODEBASE_ANALYSIS.md) に定める。

**06. Debugging**

期待と異なる振る舞いの原因を、候補を区別する観測によって特定する。

- 含む: 再現条件の固定、原因候補の列挙、候補を区別する観測、版の二分探索、原因と症状の位置の区別
- 含まない: 変更計画のための契約調査（Codebase Analysis）、修正の実装（Implementation Workflow）
- 主な出力: Diagnosis Record（再現条件、確定した原因と根拠、棄却した候補、残る仮説、修正後の確認条件）

調査手順と完了条件は [Debugging 詳細設計](plugin/references/DEBUGGING.md) に定める。Implementation Workflow の一工程から独立させたのは、原因調査だけの依頼でも手順を適用するためである。

### Engineering

**02. Software Design**

要求と制約から責務、境界、抽象化、変更方針を決める。

- 含む: 責務分離、適切な抽象化、設計原則、過剰設計の回避、負債の扱い
- 含まない: リポジトリの事実調査、コードスタイルの細則、最終品質判定
- 主な出力: 設計判断、代替案と採用理由、影響範囲

設計判断の手順と完了条件は [Software Design 詳細設計](plugin/references/SOFTWARE_DESIGN.md) に定める。

### Quality

**03. Code Quality Engineering**

実装時に読みやすく、変更しやすく、複雑さを制御したコードを書くための基準を適用する。

- 含む: 命名、関数粒度、重複、局所的な複雑性、可読性、保守性
- 含まない: 言語固有の網羅的な書式規則（linter/formatterに委譲）、リポジトリ調査、独立レビュー
- 主な出力: 実装判断と品質セルフチェック

詳細な判断基準と適用例は [Code Quality Engineering 詳細設計](plugin/references/CODE_QUALITY_ENGINEERING.md) に定める。

### Execution

**04. Implementation Workflow**

調査から実装、検証、差分確認までの進行を管理する。

- 含む: 作業分解、変更、必要なテスト・検査の選択と実行、差分確認、必要な整理
- 含まない: 設計・品質標準の再定義、独立した合否判定
- 主な出力: 変更差分、実施した確認と結果、残課題

変更の進め方と引き継ぎは [Implementation Workflow 詳細設計](plugin/references/IMPLEMENTATION_WORKFLOW.md) に定める。

### Assurance

**05. Implementation Review**

実装者とは独立した視点で、要求・設計・品質・回帰リスクを評価する。

- 含む: 要求との整合性、重大な品質問題、回帰、不必要な変更、証拠に基づく指摘、修正後の再確認
- 含まない: 網羅的な書き直し、機械検査の代替、根拠のない好みの押し付け
- 主な出力: 重大度順の指摘、合否、未確認事項

判定手順と修正後の再確認は [Implementation Review 詳細設計](plugin/references/IMPLEMENTATION_REVIEW.md) に定める。

**06. Spec Reconstruction（試案）**

仕様を伏せた復元を依頼された変更に適用する。別エージェントが実装差分から振る舞いを復元し、メインエージェントが合意済みの仕様と照合する。呼び出し側から見える振る舞いが変わる場合は、インタフェースだけを読んだ別の復元役の結果も照合する。依頼で復元に使う入力が指定されていれば、その指定に従う。

- 主な出力: 入力と仕様項目ごとの復元結果、根拠、最終版での判定

復元役への入力、修正後の再評価、完了条件は [仕様復元の詳細設計](plugin/references/SPEC_RECONSTRUCTION.md) に定める。

## 5. 初期実装の優先順位

1. **Code Quality Engineering** — 生成時の判断基準を整える。
2. **Codebase Analysis** — 既存コードの事実と品質を見分け、模倣先を選ぶ。
3. **Implementation Review** — 変更を独立した基準で評価し、改善サイクルを閉じる。

Software Design と Implementation Workflow はこの3つの基本入出力を定めた後に作る。共通ルールは全 Skill を支える最小限の規則に限定する。

## 6. 依存関係と標準フロー

```text
Implementation Workflow が変更全体を進行
  調査       Codebase Analysis で必要な Context を取得
  原因特定   不具合で原因が未特定なら Debugging で確定
  設計       境界や契約に判断が必要なら Software Design を適用
  実装       Code Quality Engineering を適用
  検証       差分と検査結果を記録
  レビュー   Implementation Review で判定し、指摘に応じて該当工程へ戻る
```

- 小さな局所変更では Software Design を独立工程として起動せず、判断が必要な場合だけ呼び出す。
- コード変更を伴う依頼の入口は Implementation Workflow とする。Code Quality Engineering はその実装工程で適用し、単独では実装方法の相談やセルフチェックだけの依頼で起動する。
- Code Quality Engineering は実装時に適用し、Implementation Review は成果物を別途評価する。
- Hooks / Tools はフォーマット、静的解析、テストなどを担当する。結果は Review の証拠として使う。
- Review の指摘を直した場合、変更箇所と関連する回帰リスクを再確認する。
- 仕様復元を依頼された場合は、選んだ入力を最終版から取り出して Spec Reconstruction を行う。

実装前の要求は、判別例が不足する判断に絞って再照合する。誤判断の影響が大きい項目には復元による確認を追加できる。 [段階的な仕様形式化の設計案](SPEC_FORMALIZATION_DESIGN.md#対象を絞った再照合)

## 7. 起動条件と入出力の共通契約

各 Skill は次の項目を必ず定義する。

- **Trigger**: いつ使うか、いつ使わないか
- **Inputs**: 必須情報、任意情報、未取得時の扱い
- **Procedure**: 判断の順序と具体的な行動
- **Outputs**: 後続工程が使える明示的な成果物
- **Evidence**: 判断を支える観測・差分・検査結果
- **Exit criteria**: 完了とみなす条件
- **Escalation**: 情報不足、重大なリスク、競合時の扱い

未取得情報を事実として補完しない。小さな作業では出力を簡潔にし、形式を埋めること自体を目的にしない。

## 8. 品質評価

### Skill 自体の評価

- 起動条件が識別可能で、無関係な作業に過剰適用されない。
- 責務と非責務が他 Skill と区別できる。
- 入力、出力、完了条件が具体的である。
- 観測された Context を品質 Standards と取り違えない。
- 判断に証拠を求め、推測を明示させる。
- エージェントやリポジトリを変えても意味が維持される。

### 実行結果の評価

- 要求を満たし、範囲外の変更を抑えている。
- 設計と実装が整合し、理解しやすく保守可能である。
- 適切な検査が実施され、結果と未実施項目が報告されている。
- Review の重大な未解決指摘がない。

数値評価を導入する場合は、評価者間の一致度と実際の欠陥検出への有用性を確認してから採用する。点数だけで合否を決めない。

各 Skill の評価課題と期待結果は [Skill の評価課題](evaluation/SKILL_EVALUATION.md) に置き、配布する `plugin/` には含めない。評価されるエージェントが答えを読めば、Skill の効果を測れないためである。課題には配布する詳細設計の判断例とは別の題材を使う。

各 Skill を残すか判断するには、その Skill だけを外した版と比べる評価を使う。[予備実行](evaluation/ablation/README.md)ではプラグインなしでも全課題に合格したため、個別除外の本実行はまだ行っていない。ハーネス全体の有無を比べた [タスクボードの比較](evaluation/task_board/README.md) のように、複数の Skill を同時に変えた結果から、個別の Skill の効果は判断しない。

段階的な仕様形式化の標準手順と復元を追加した場合の差は、[採用判断と評価結果](SPEC_FORMALIZATION_DESIGN.md#採用判断と評価結果)に記録する。

## 9. 重複・競合を抑える運用ルール

1. 各基準には主担当 Skill を一つ定め、他 Skill は参照する。
2. 共通ルールには「常に適用する短い原則」だけを置く。
3. Skill に含める同じ原則は、独自手順として必要な部分に限定し、共通ルールの複製を避ける。
4. Context Record は事実・根拠・確度を記録し、Standards の判定欄を分離する。
5. 基準同士が衝突したら、要求と安全・正確性を優先し、衝突と採用理由を記録する。
6. 機械的に判定できる条件は Hook / Tool に移し、Skill は意味的判断に集中する。
7. Skill の変更時は、責務表、依存関係、重複、実例での動作を合わせて見直す。

## 10. エージェント非依存性

- 本仕様の用語、判断基準、成果物契約を規範部分とする。
- 各エージェント固有のSkill配置、フロントマター、起動構文、Hook APIはアダプター部分とする。
- アダプターは規範の意味を変えず、対応できない機能は制約として明記する。
- リポジトリ固有の指示やポリシーは Context / 制約として取り込み、汎用 Standards を黙って上書きしない。

## 11. 段階的な設計・導入

1. 本仕様の用語・責務・範囲を確定する。
2. Code Quality Engineering の詳細設計と適用例を作る。
3. Codebase Analysis と Implementation Review を設計し、3 Skill 間の境界を確認する。
4. 残る2 Skill、共通ルール、Context Record の形式を設計する。
5. 対象エージェント向けアダプターを作る。
6. 複数の異なるリポジトリと変更規模で評価し、重複や過剰手順を調整する。

### Codex 向けアダプター

入口を [plugin/skills](plugin/skills/) に置き、共通ルールと詳細設計を plugin/references に収める。それぞれの説明文に起動条件を記し、本文から共通ルールと担当 Skill の詳細設計を相対パスで参照する。

例えばプラグインをインストールした Codex で「`$codebase-analysis` を使い、読み取り失敗後に再試行できるかを調べて」と依頼できる。配布単位は `plugin/` とし、Skill と参照文書をまとめる。リポジトリ用マーケットプレイスは `.agents/plugins/marketplace.json` から `./plugin` を参照する。

配置場所と呼び出し方の仕様は [OpenAI の Skills ガイド](https://developers.openai.com/codex/skills/) を参照する。

Codex 向けには独立レビュー用の Agent を提供していない。Codex で Implementation Review を使う場合、実装と同じ実行主体による確認は「自己検証」と記録する。

### Claude Code 向けアダプター

Skill と参照文書は Codex 向けと共有し、マニフェストを `plugin/.claude-plugin/plugin.json`、マーケットプレイスを `.claude-plugin/marketplace.json` に置く。

独立レビュー用の Agent は提供しない。初期の版は implementation-reviewer Agent を提供し、Implementation Workflow の最後に起動するよう定めていたが、評価（[evaluation/evolution](evaluation/evolution/README.md)）では Sonnet は Skill の使用を指示しても一度も起動せず、Opus は毎回起動して費用が約2倍になったうえ、判定は毎回合格で正しさに差を生まなかった。そのため 0.5.0 で取り除いた。Codex 向けと同じく、実装と同じ実行主体による確認は「自己検証」と記録する。

セッションの開始時に、コード変更の検証の決まり（[verification-rules.md](plugin/hooks/verification-rules.md)）を SessionStart フックで文脈に加える（[hooks.json](plugin/hooks/hooks.json)）。評価（[evaluation/evolution](evaluation/evolution/README.md)）では、モデルは通常の利用で Skill をほとんど起動しなかった一方、Skill の使用を指示した群は自前テストが多く、変異体の検出率が高かった。その群が実際に読んでいたのは Implementation Workflow の検証と差分確認の手順、共通ルールの完了報告だけだったため、その部分を常に届く短い決まりにした。フックは Skill の起動を強制せず、起動するかどうかはモデルの判断に残す。

## 付録　0.5.0 で廃止した独立レビュー用 Agent

以下は旧版の動作記録である。実装者の会話を引き継がない新しい文脈で起動し、編集用のツールを持たない。検査やテストを実行するため Bash は許可しており、Bash による書き込みは本文の指示でのみ禁じている。プラグインで配布する Agent では `permissionMode` と `hooks` が無視されるため、設定で強制する手段はない。`${CLAUDE_PLUGIN_ROOT}` を使って参照文書を読み、Implementation Review の手順で判定する。呼び出し名は `engineering-harness:implementation-reviewer` になる。作業ツリーの未コミット差分をレビューできるよう、`isolation: worktree` は指定しない。仕様は [Claude Code の Subagents ガイド](https://code.claude.com/docs/en/sub-agents) を参照する。
