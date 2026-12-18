# Engineering Harness

Codex と Claude Code で、既存コードの調査から実装・検証・レビューまでを支援するプラグインです。既存コードから確認した事実と、変更に適用する品質基準を分けて記録します。

## クイックスタート

このリポジトリのルートディレクトリで、利用する環境に対応するコマンドを実行します。配布するのは [plugin/](plugin/) です。評価課題と採点表は作業対象にコピーしません。

### Codex

`codex plugin` が使える CLI でローカルのマーケットプレイスを登録します。

```sh
codex plugin marketplace add "$PWD"
codex plugin add engineering-harness@engineering-harness-local
```

対象プロジェクトで新しいセッションを開き、例えば「`$codebase-analysis` を使い、読み取り失敗後に再試行できるか、呼び出し元とテストから調べて」と依頼します。

更新するときは、リポジトリを最新にしてから `codex plugin add` をもう一度実行します。Codex はインストール時にプラグインを版ごとのキャッシュに写して使うため、リポジトリを更新しただけでは入れ替わりません。ローカルのマーケットプレイスなので `codex plugin marketplace upgrade` は不要です。

```sh
git pull
codex plugin add engineering-harness@engineering-harness-local
codex plugin list
```

一覧の VERSION が `plugin/plugin.json` の版と同じになったら、新しいセッションを開きます。

### Claude Code

次のコマンドで、このセッションにだけプラグインを読み込みます。移動先は対象プロジェクトに置き換えてください。

```sh
plugin_dir="$PWD/plugin"
cd /path/to/project && claude --plugin-dir "$plugin_dir"
```

`/engineering-harness:implementation-review` に続けて対象差分と期待する動作を指定します。セッション開始時に[検証と判断の決まり](plugin/hooks/verification-rules.md)も読み込まれます。

## 依頼に合う Skill を選ぶ

| 依頼 | Skill | 主な成果物 |
|---|---|---|
| 既存の契約と依存先を調べる | [codebase-analysis](plugin/skills/codebase-analysis/SKILL.md) | 根拠と未確認事項 |
| 責務やインタフェースを決める | [software-design](plugin/skills/software-design/SKILL.md) | 設計案と判断理由 |
| 命名や分割の妥当性を検討する | [code-quality-engineering](plugin/skills/code-quality-engineering/SKILL.md) | 改善案 |
| 機能を追加・修正する | [implementation-workflow](plugin/skills/implementation-workflow/SKILL.md) | 差分と検証結果 |
| 修正前に原因を調べる | [debugging](plugin/skills/debugging/SKILL.md) | 再現条件と原因の根拠 |
| 変更を判定する | [implementation-review](plugin/skills/implementation-review/SKILL.md) | 判定と指摘 |
| 差分や公開仕様から別のエージェントに振る舞いを復元させる | [spec-reconstruction](plugin/skills/spec-reconstruction/SKILL.md) | 合意済み仕様との照合結果 |

実装者自身によるレビューは自己検証として記録します。仕様復元では[復元役のアクセス制限](plugin/references/SPEC_RECONSTRUCTION.md#復元役のアクセス制限)を確認できない場合、独立した評価を保留します。

## 評価結果と限界

配布設定は 0.9.2 です。0.9.2 では、複数の詳細設計に書いていた原則を共通ルールにまとめました。0.9.1 で4つの Skill に加えた検討と変更を止める基準（YAGNI）は、共通ルールの作業の範囲に一度だけ書き、Software Design は採用する案、Codebase Analysis は調べる経路、Implementation Workflow は差分、Implementation Review は指摘の対象に、それを当てはめます。期待結果が要求や契約から一つに決まらないときに具体例を示して要求元に確認する手順も、共通ルールに寄せました。0.9.1 の基準の効果は下表の「検討の上限」と「3つの Skill の上限」で、0.9.2 の配置での効果は「共通ルールへの集約」で測りました。最初の文面では、Implementation Workflow の作りすぎを抑える効果は保たれた一方、Software Design で再試行を使い切った後の扱いを Opus が10回中2回落としました。そこで、途中で止まったときに結果をどう扱うかも範囲の内側にあり、要求から決まらなければ要求元への確認事項に挙げると共通ルールに加え、20回中20回でその扱いを決めるか確認する形に戻ったことを確かめました。調査・設計・レビューだけの依頼では永続的な変更を残さず、必須検査の結果が最終版にも当てはまるかを確認します。仕様復元で既存の編集と今回の変更を分ける場合は、着手前に[実装差分の抽出手順](plugin/skills/spec-reconstruction/references/DIFF.md)を確認してください。

以下の旧版の測定値から、現行版や個別 Skill の改善幅は判断できません。

| 評価 | 対象と結果 |
|---|---|
| [起動条件](evaluation/skill_routing/results.md) | Claude Code 2.1.332、0.9.0 の19問を各2回。Opus は38回中31回、Sonnet は18回一致。不一致はほぼすべて「どの Skill も起動しない」で、起動しないことを期待する3問は両モデルで全回起動しなかった。0.3.0 の当時の10問は20回一致 |
| [継続的な変更](evaluation/evolution/README.md) | 0.3.0〜0.4.1。Sonnet の social 課題で自前テスト数と変異体検出率が改善。隠しテストでの正しさに一貫した改善は確認できず。検証の決まりの 1〜4 を判断に委ねた版（判断の決まりを足す前）は 0.7.3 と比べ、変異体検出率と正しさを保ったまま自前テスト約3割減、費用約7%減 |
| [判断の決まり](evaluation/judgment/README.md) | 0.7.0 と 0.7.1 の文面（0.7.4 は 0.7.1 と同じ）。Sonnet で、方針への推定・未確認の記載は増えた。判断の結果は、経費精算の課題では決まりのない群と分かれたが、ほかの2課題では差がなく、0.7.1 の直しの効果は判断できず |
| [個別除外](evaluation/ablation/README.md) | 0.9.0、Sonnet、17課題×9条件×3回。どの Skill を外しても合計は全部入り（43/51）より下がらず、プラグインなしも 43/51。通常の利用では課題の Skill が3回に1回しか起動されず、多くの課題は天井。検索の切り分け課題は、Debugging を起動した回（使用を指示した群を含む）のほうが合格が多かった。詳細設計の手順の節を判断の基準に置き換えた版を 0.8.2 と比べ、仕様復元を除く6つのどれでも結果は落ちず（Skill の効果が見えた Debugging でも基準だけで同じ効果、ほかは天井）。0.9.0 で採用 |
| [検討の上限](evaluation/ablation/README.md#検討の上限を加えた版の比較091) | 0.9.0 と 0.9.1、軽量なワークフローエンジンの設計課題、Skill を起動させた群で各10回。Opus は、採用した設計の要求外の要素（判定役が数えた探索的な指標）が平均 7.35 から 2.85 に減り、依頼にない定義のバージョン管理による不合格（10回中3回）がなくなった。Sonnet は 0.9.0 でも少なく差は見えず。失敗と再実行の扱いはどちらも落ちなかった。YAGNI の語は要求外の要素を減らさなかったが、除くと再試行を使い切った後の扱いを落とす回が20回中4回あり、添えた版を採用 |
| [共通ルールへの集約](evaluation/ablation/README.md#共通ルールにまとめた版の比較092) | 0.9.1 と 0.9.2、Skill を起動させた群で各10回。アップロードの上限の実装では、上限を変えられる仕組みを加えた回が20回中2回と4回で（どれも非公開のフィールド）、0.9.1 の効果は保たれた。ワークフローエンジンの設計（Opus）では、最初の文面で要求外の要素が 2.80 から 1.45 に減った一方、再試行を使い切った後に完了済みの手順をどうするかを決めず確認事項にも挙げない回が10回中2回あった（0.9.1 は0回、p ≈ 0.10）。途中で止まったときの扱いを共通ルールに加えた文面（配布する 0.9.2）では20回中0回で、要求外の要素は 2.35 と 0.9.1 と差が見えず。既存の5課題（Sonnet、各5回）への副作用なし |
| [3つの Skill の上限](evaluation/ablation/README.md#3つの-skill-の上限の比較091) | 0.9.0 と 0.9.1、Skill を起動させた群で各10回。Implementation Workflow（アップロードの上限の実装）では、0.9.0 が両モデルの20回すべてで上限を変えるオプションなどを加えたのに対し、0.9.1 は4回（どれも非公開のフィールド）で、隠しテストとテストが確かめる場合は同じだった。Codebase Analysis（通知の経路の調査）は報告の中身が変わらず、Implementation Review（送料無料の差分）は 0.9.0 でも要求にない部分の削除をほぼ勧めていて差は見えず。既存の4課題（Sonnet、各5回）への副作用なし |
| [仕様形式化](evaluation/spec_formalization/README.md) | 要求を形式仕様へ変換する過程の比較。実装からの仕様復元は[別の課題](evaluation/SKILL_EVALUATION.md#spec-reconstruction)で扱う |

## 保守と検証

[全体設計](AGENT_HARNESS_DESIGN.md)と[仕様形式化の設計](SPEC_FORMALIZATION_DESIGN.md)を参照し、変更した Skill の[評価課題](evaluation/SKILL_EVALUATION.md)を確認します。Git、Go 1.24 以上、Python 3.9 以上（比較評価の既存の Python 課題の採点に使う）を使い、ルートで次を実行します。

```sh
go -C evaluation run ./check_docs
go -C evaluation vet ./internal/... ./ablation ./evolution ./task_board ./check_docs ./extract_diff ./judgment ./skill_routing
go -C evaluation test ./internal/... ./ablation ./evolution ./task_board ./check_docs ./extract_diff ./judgment ./skill_routing
go -C evaluation/ablation run . selftest
```

1つ目はローカルリンク、配布設定と共通ルールの同期、評価対象の対応、2つ目と3つ目は評価の道具（Go）と配布する差分抽出スクリプト、4つ目は比較評価の課題の言語の規則と機械採点の動作を確認します。task_board のテストは Chrome があるときだけブラウザを動かします。継続進化型の評価の採点の検証には Rust も必要で、手順は [evolution の README](evaluation/evolution/README.md#使い方) にあります。判断の決まりの評価の課題の自己検査には Rust と Go 1.27 以上が必要で、手順は [judgment の README](evaluation/judgment/README.md#使い方) にあります。モデルによる採点や起動確認には別途 Claude Code が必要です。再評価時は対象コミット、プラグイン版、実行日、モデル、CLI 版、試行数を結果に添えます。
