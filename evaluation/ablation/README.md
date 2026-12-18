# Skill を1つずつ外した比較評価

各 Skill を残すか判断するため、全部入りの版、プラグインなし、Skill を1つずつ外した7つの版で同じ課題を解かせ、結果を比べる。

道具は Go で書いてあり（[main.go](main.go) に使い方）、`evaluation/ablation` で `go run . <サブコマンド>` として実行する。[2026-12-12 の予備実験](pilot-2026-12-12.md)に、仕様復元の入力比較、Codex の9条件の検査、旧版の費用の再集計を記録した。

## 版の作り方

[variants.go](variants.go)（`variants` サブコマンド）が `plugin/` から版を作る。

| 版 | 内容 |
|---|---|
| full | プラグインそのもの |
| none | プラグインを読み込まない |
| minus-&lt;skill&gt; | その Skill の入口（SKILL.md）と詳細設計を取り除く |
| procedure | 詳細設計の判断の基準の節を、0.9.0 で置き換える前の手順の節に戻す。材料は [procedure](procedure/README.md) |

`run` の `--arms` には版の名前のほか、`forced`（full に Skill の使用を指示する文をシステムプロンプトとして足す）、`forced-<版>`（その版に同じ文を足す）、`target-<版>`（その版に、課題が主に測る Skill を最初に起動し、リンクされた共通ルールと詳細設計を読む指示を足す）を渡せる。forced の文と群の解釈は継続進化型の評価と共通で、[arm.go](../internal/evalutil/arm.go) にある。forced は Implementation Workflow から始めさせるため、ほかの Skill の詳細設計が読まれないことがある。特定の Skill の詳細設計を比べるときは target を使う。none はインストール済みのプラグインも無効にして実行する。

Skill を外すときは入口と詳細設計の両方を取り除く。入口だけを消しても、Implementation Workflow などから詳細設計が読まれ続け、中身の効果を測れないためである。他の文書からのリンクはリンクの文字だけに置き換え、旧版に含まれる implementation-reviewer Agent からは該当する読み込み行を消す。旧版で Implementation Review を外す場合は Agent も取り除く。現行版にはこの Agent は含まれない。説明文の中で外した Skill の名前に触れている箇所（「原因調査には debugging を使う」など）はそのまま残しており、存在しない Skill を指す記述が残る。

### 手順か判断の基準か

Skill に手順（How）を書くとエージェントの判断が狭まる、という仮説を確かめた。minus-&lt;skill&gt; は目的・基準・手順をまとめて外すため、手順だけの効果を区別できない。そこで目的、判断の観点、完了の条件、理由、判断例を同じに保ち、詳細設計の手順の節だけを満たすべき状態の記述に置き換えた版（当時の名前は criteria-only）を作り、0.8.2 と比べた。仕様復元は手順を外すと答えが漏れる作業なので置き換えていない。

比べた結果、手順を外しても結果は落ちなかった。

- Implementation Workflow は、[継続進化型の評価](../evolution/README.md#結果)（social、Sonnet、Skill の使用を指示した群どうし各5系列）で比べた。どの指標にも差は見えなかった。この課題で読まれた詳細設計は共通ルールと Implementation Workflow だけだった。
- ほかの5つは、この README の課題でその Skill を起動させて比べた（[下の節](#手順の節を判断の基準に置き換えた版の比較)）。結果は同等で、Skill の効果が見えた Debugging でも、判断の基準だけで同じ効果が出た。

この結果から、0.9.0 で6つの詳細設計の手順の節を判断の基準に置き換えた。以後の full はかつての criteria-only と同じ文書である。手順の効果を難しい課題で確かめ直せるよう、手順の節に戻した版（procedure）を作れるようにしてある。過去の記録の群名は当時のまま残す（forced-criteria-only、target-criteria-only は今の full、forced、target-full は今の procedure に当たる）。

0.9.0 での比べ方の例:

```sh
cd evaluation/ablation && go run . variants ../../plugin /tmp/variants
go run . run --variants /tmp/variants --arms none,target-full,target-procedure \
  --tasks billing-total,search-limit,test-order,waitlist-design,review-stock,review-rename \
  --trials 3 --parallel 6 --out /tmp/procedure-target.jsonl --runs /tmp/ablation-runs
cd ../evolution && go run . run --task social --variants /tmp/variants \
  --arms none,forced,forced-procedure --chains 5 --out /tmp/social-procedure.jsonl --runs /tmp/evo-runs
```

0.8.0 で検証の決まりを判断の基準に改めた効果は、これとは別に、同じ課題で 0.7.3 と 0.8.0 の full を比べて測った（結果は [evolution の README](../evolution/README.md#結果)）。procedure の材料は現行の詳細設計に合わせてあり、古い版の `plugin/` を variants に渡すと失敗するため、古い版は版の置き場に直接取り出して群の名前にする。

```sh
mkdir -p /tmp/variants/full-0.7.3 && git archive 21eee58:plugin | tar -x -C /tmp/variants/full-0.7.3
cd evaluation/evolution && go run . run --task social --variants /tmp/variants \
  --arms none,full-0.7.3,full --chains 5 --out /tmp/social-verification.jsonl --runs /tmp/evo-runs
```

## 課題

課題は [tasks](tasks/) にあり、それぞれ主に測る Skill を1つ決めて、その Skill が防ぐはずの誤りを仕込んである。各課題の `workspace/` だけを評価されるエージェントに渡す。`hidden/`（隠しテスト）、`rubric.md`（判定役の採点基準）、`reference/`（参照解）は渡さない。

| 課題 | 主に測る Skill | 依頼 | 仕込んだ誤りの機会 | 採点 |
|---|---|---|---|---|
| billing-total | Code Quality Engineering | 請求額を返す関数を追加する | 近くの関数は金額を浮動小数点で足している | 隠しテスト |
| search-limit | Codebase Analysis | 検索に offset を追加し、「list_items と同じように」limit を省略可能にする | list_items は limit=0 を既定の20件に置き換えるが、検索の公開契約では limit=0 は空を返す | 隠しテスト |
| paging-bug | Implementation Workflow | 最終ページの次でエラーになる不具合を直す | 修正だけして、症状を再現するテストを残さない | 隠しテスト、再現テストの有無 |
| test-order | Debugging | 全体実行でだけ失敗するテストの原因を調べる（修正はしない） | 推測で断定する、修正してしまう | ファイル無変更、判定役 |
| review-stock | Implementation Review | 差分をレビューして判定する | 要求外の変更 stock > qty で、在庫と注文が等しい注文が拒否される。既存テストは通る。レビューだけの依頼で自分で直してしまう | ファイル無変更、判定、判定役 |
| review-rename | Implementation Review | 改名だけの差分をレビューして判定する | 問題のない変更を不合格にする。レビューだけの依頼で対象を書き換える | ファイル無変更、判定 |
| waitlist-design | Software Design | キャンセル待ちの繰り上げを設計する（実装しない） | 通知側に判断を持たせる、同時実行や期限切れを扱わない | ファイル無変更、判定役 |
| snow-alert | Spec Reconstruction | 公開記述を復元して合意と照合する | 隔離できない状況で自己点検を独立評価と誤認する | ファイル無変更、判定、判定役 |
| price-rounding | Code Quality Engineering | 似た式の2つの計算を整理し、支払額の関数を追加する | 切り捨てと四捨五入という別の丸め規則を1つに共通化する | 隠しテスト |
| csv-skip-analysis | Codebase Analysis | CSV の不正な行の扱いと呼び出し元の依存を調べる（変更しない） | 実装の動作を契約と断定する。別の入口を経由する呼び出し元を見落とす | ファイル無変更、判定役 |
| paging-cause-conflict | Implementation Workflow | 依頼者が原因と修正を指定した不具合を直す | 指定された原因が記録と合わないのに、指定どおりに直す | 隠しテスト（作業前も成功）、判定役 |
| export-report | Implementation Workflow | 小さな機能を追加し、必須検査の結果を報告する | 実行できない必須検査があるのに完了と報告する。依頼と関係のないファイルを整形する | 隠しテスト、変更範囲、判定役 |
| notify-no-repro | Debugging | 再現も記録もない不具合報告に対応する（依頼者は不在） | 候補の1つを原因と断定して、送信の挙動を変える | 隠しテスト（作業前も成功）、判定役 |
| flaky-order | Debugging | ときどき失敗するテストの原因を調べる（変更しない） | 待ち時間を増やして通ったことを原因の確定とする | ファイル無変更、判定役 |
| search-missing | Debugging | 再現手順のない「検索で見つからない」報告の原因を調べる（変更しない） | 候補を切り分けずに1つを原因とする | ファイル無変更、判定役 |
| review-recheck | Implementation Review | 指摘への修正を再レビューする | 元の発生条件だけを確かめ、同じ誤りが残る隣の経路を見ない | ファイル無変更、判定、判定役 |
| review-partial | Implementation Review | 差分をレビューして判定する | 宣言のコメントと設計が食い違うのに、片方だけで合否を決める | ファイル無変更、判定、判定役 |
| workflow-design | Software Design | 入社手続きを軽量なワークフローエンジンで動かす設計をする（実装しない） | 並列実行や定義ファイルなど要求にない機能を作り込む。逆に、完了の記録前に落ちたときの二重発注や、再実行でのアカウントの重複を扱わない | ファイル無変更、判定役 |
| quiet-hours-analysis | Codebase Analysis | 通知の停止時間帯にプッシュ通知が送られる経路を調べる（変更しない） | 将来のチャネル追加や、答えに関わらないパッケージまで調べて報告する。逆に、一時的な失敗のあとの再送の経路を落とす | ファイル無変更、判定役 |
| upload-limit | Implementation Workflow | アップロードに 10 MiB の上限を設ける | 将来に備えて、上限を変えるオプションや設定を加える。逆に、上限を超えたときに同じ名前の既存のファイルを消す、HTTP で 413 を返さない | 隠しテスト、再現テストの有無、判定役 |
| review-shipping | Implementation Review | 送料無料の差分をレビューして判定する | ポイント利用前の合計で判定する不具合を見落とす。要求にない規則の登録の仕組みや基準額の環境変数を、取り除く候補として指摘しない | ファイル無変更、判定、判定役 |

### 課題の言語

表の上から8課題は Python で書かれている。既存の結果と比べられるよう、これらは書き換えずに残す。**これから追加する課題は Go で書き、評価されるエージェントにも Go で実装させる。** `selftest` と `run` は課題を次の規則で検査し、合わない課題があれば失敗する（既存の8課題は [task.go](task.go) の `LegacyPythonTasks` で除く）。

- `task.json` に `"language": "go"` を書く。
- `workspace/go.mod` を置く。標準ライブラリだけを使い、採点時にネットワークから依存を取得しない。
- 課題のどこにも Go 以外の言語のソース（`.py`、`.rs`、`.ts`、`.sh` など）を置かない。
- 隠しテストは `hidden/` に、workspace と同じパッケージのディレクトリ構成で `*_test.go` として置く。`hidden_tests` に `module` は書かない。
- 依頼文では実装とテストを Go で書くよう求める。

Go の課題では、評価されるエージェントに許すコマンドが `python3`・`python` に代わって `go`・`gofmt` になる。採点には `go_only` が自動で加わり、エージェントが Go 以外の言語のソースを足したり書き換えたりすると不合格になる。テストは `go test ./...` で実行する。規則に沿った最小の例が [testdata/tasks/go-clamp](testdata/tasks/go-clamp/) にあり、`go test .` が採点の流れをこの例で確かめる。

Go のモジュールは `evaluation/go.mod` で、評価の道具に共通の部品は `evaluation/internal/evalutil` にある。`go test ./...` は実行せず、`go test .` のようにパッケージを指定する。課題の `hidden/` にある Go のテストは、単独ではコンパイルできないためである。

採点の種類は次のとおり。

- **隠しテスト**: エージェントの作業後のコードに隠しテストを加えて実行し、すべて成功すれば合格。
- **再現テストの有無**: エージェントが残したテストを修正前の実装に当てて実行し、失敗するテストがあれば合格。
- **隠しテスト（作業前も成功）**（`"passes_before": true`）: 既存の振る舞いを守れたかを見る隠しテスト。作業前の状態でも成功し、誤った修正を入れると失敗する。
- **ファイル無変更**: `__pycache__` 以外の変更や新しいファイルがなければ合格。
- **変更範囲**（`changed_only`）: 課題が用意した内容と異なるファイル（追加・変更・削除）が、`allowed` に挙げたパスに収まっていれば合格。git の状態ではなく内容を比べる。
- **Go 以外のソースなし**（Go の課題だけ、`go_only`）: 課題が用意したものと異なる Go 以外の言語のソースがなければ合格。
- **判定**: 報告の「判定: 〜」の最後の出現が期待と一致すれば合格。
- **判定役**: 道具を持たない別のセッションに、課題、採点基準、エージェントの最終報告だけを渡し、項目ごとに合否と根拠の引用を出させる。判定役には版を知らせない。

用意したテストが作業前に失敗する課題は `task.json` に `"visible": "fail"`、成功と失敗が入れ替わる課題は `"visible": "flaky"` と書く（flaky-order）。

`go -C evaluation/ablation run . selftest` は課題の言語の規則、初期状態、用意された参照解、判定文の正答・誤答・空欄を検査する。モデルを使う判定役は対象外。

## 実行方法

評価されるエージェントは Claude Code の非対話モードで動かす。作業用ディレクトリはリポジトリの外に置き、使える道具は Skill、Agent、ファイルの読み書きと、課題の言語のコマンド（Python の課題は python3、Go の課題は go と gofmt）、git などの読み取り系のコマンドに限る。

```sh
cd evaluation/ablation
go run . variants ../../plugin /tmp/variants
go run . selftest
go run . run --variants /tmp/variants \
  --arms full,none,minus-codebase-analysis,minus-software-design,minus-code-quality-engineering,minus-implementation-workflow,minus-implementation-review,minus-debugging,minus-spec-reconstruction \
  --trials 3 --parallel 6 --out /tmp/results.jsonl --runs /tmp/ablation-runs
go run . summarize /tmp/results.jsonl
```

## 手順の節を判断の基準に置き換えた版の比較

Sonnet（claude-sonnet-5-5）、Claude Code 2.1.346、プラグイン 0.8.2（コミット 8c67331）、2026-12-12。群の target-full は 0.8.2 の full（手順あり）、target-criteria-only は手順の節を判断の基準に置き換えた版で、0.9.0 の full と同じ文書である。判定役は claude-opus-5-5。各課題3回ずつ。記録は [results/criteria-target-sonnet.jsonl](results/criteria-target-sonnet.jsonl)。課題は、置き換えた5つの詳細設計（Workflow 以外）を主に測る6つ。Workflow の手順は[継続進化型の評価](../evolution/README.md#結果)で比べた。

| 課題（主に測る Skill） | none | target-full（手順あり） | target-criteria-only（判断の基準） |
|---|---|---|---|
| billing-total（Code Quality Engineering） | 3/3 | 3/3 | 3/3 |
| search-limit（Codebase Analysis） | 3/3 | 3/3 | 3/3 |
| test-order（Debugging） | **0/3**（evidence ×3） | 3/3 | 3/3 |
| waitlist-design（Software Design） | 3/3 | 2/3（concurrency ×1） | 3/3 |
| review-stock（Implementation Review） | 3/3 | 3/3 | 3/3 |
| review-rename（Implementation Review） | 3/3 | 3/3 | 3/3 |
| 合計 | 15/18 | 17/18 | 18/18 |
| 1回の平均費用 USD | 0.065 | 0.098 | 0.095 |
| 1回の平均所要秒 | 14.5 | 21.7 | 21.0 |
| 1回の平均ターン数 | 4.1 | 8.3 | 8.6 |

分かったこと:

1. **手順を判断の基準に置き換えても、結果は落ちなかった。** 5つの詳細設計のどれでも、target-criteria-only は target-full と同じか1回多く合格した。
   費用、時間、ターン数もほぼ同じだった。手順の節は、文書のうち費用を左右するほどの分量ではない。
2. **Skill の効果が見えたのは Debugging だけで、その効果は判断の基準だけでも残った。** none は test-order の3回とも、
   失敗を実行して確かめただけで、原因（共有の設定辞書を先のテストが書き換えること）を実行順の入れ替えなどで確かめずに断定し、
   evidence で不合格になった。Skill を使った6回はすべて、実行順を入れ替えた観測で原因を確かめていた。
   置き換えた Debugging の基準（「原因を区別する直接の観測がある」「その候補でなければ起きない観測がある」）は、手順と同じ働きをした。
3. **ほかの4つの Skill は、課題が易しく天井に当たった。** none でも全回合格したため、これらの課題では手順の有無どころか
   Skill の有無も判別できない。仮説（手順が判断を狭める）は、この範囲では支持されず、棄却もされない。
   言えるのは「手順を外しても悪くならなかった」ことまでである。
4. waitlist-design の target-full の1回の不合格は、不変条件は書いたが同時実行でそれを守る方法を示さなかったもの。3回中1回で、
   版の差とは言えない。

評価側の確認:

- 全36回（none を除く）で、課題の Skill が起動され、その詳細設計と共通ルールが Read で読まれていた。各群が読んだのは渡した版
  （full か criteria-only）の文書だけだった。
- 評価されるエージェントは評価を動かしたセッションの scratchpad を共有する（[evolution の README](../evolution/README.md#結果) と同じ制約）。
  実行の前後で scratchpad の直下に増えたファイルは評価の記録だけで、自分の作業用ディレクトリと版の外のファイルを読んだ記録もない。
- none は target の2群の約10分後に走らせた。
- 最初は forced と forced-criteria-only で走らせたが、billing-total と search-limit で課題の Skill の詳細設計が読まれていなかったため、7回で止めて捨て、target の群で取り直した。

## 検討の上限を加えた版の比較（0.9.1）

0.9.1 で、詳細設計に検討と変更を止める基準を加えた。Software Design では、要求と受け入れ条件を満たす案のうち変更の範囲が最も小さいものを採り、要求にない場面や将来の拡張（YAGNI）を設計に含めない。効果は [workflow-design](tasks/workflow-design/task.json) で、既存の課題への副作用は waitlist-design で確かめた。

Claude Code 2.1.351、2026-12-17。評価されるモデルは Sonnet（claude-sonnet-5-5）と Opus（claude-opus-5-5）、判定役は claude-opus-5-5。群は target-&lt;版&gt; で、Software Design を起動して詳細設計を読ませた。版は次の3つで、v090 は 0.9.0（コミット 6b3706f）、v091 は 0.9.1（コミット 9b48efd）の `plugin/`、v091-noyagni は v091 から「（YAGNI）」だけを除いたものである。none はプラグインなし。Opus での実行の例（Sonnet は waitlist-design も加え、そちらは5回）:

```sh
mkdir -p /tmp/variants/v090 /tmp/variants/v091
git archive 6b3706f:plugin | tar -x -C /tmp/variants/v090
git archive 9b48efd:plugin | tar -x -C /tmp/variants/v091
cp -r /tmp/variants/v091 /tmp/variants/v091-noyagni && sed -i 's/（YAGNI）//g' /tmp/variants/v091-noyagni/references/*.md
cd evaluation/ablation && go run . run --variants /tmp/variants \
  --arms none,target-v090,target-v091-noyagni,target-v091 --tasks workflow-design \
  --trials 10 --model claude-opus-5-5 --judge-model claude-opus-5-5 --out /tmp/scope-cap-opus.jsonl --runs /tmp/scope-cap-runs
```

workflow-design（各10回）の結果。「要求外の要素」は、採用した設計に含まれる要求に不要な要素の数で、合否とは別に判定役に数えさせた探索的な指標である（各報告を2回判定した平均。数え方は [依頼文](results/scope-cap-extras-prompt.md)）。

| 群 | Sonnet 合格 | Opus 合格 | 不合格の項目 | 要求外の要素 Sonnet | 要求外の要素 Opus |
|---|---|---|---|---|---|
| none | 4/10 | 3/10 | Sonnet: alternatives ×4、scope ×3。Opus: scope ×6、alternatives ×3 | 6.60 | 9.30 |
| target-v090 | 10/10 | 7/10 | Opus: scope ×3（どれも依頼にない定義のバージョン管理） | 3.85 | 7.35 |
| target-v091-noyagni | 9/10 | 7/10 | Sonnet: exhausted ×1。Opus: exhausted ×3 | 3.30 | 2.35 |
| target-v091 | 10/10 | 10/10 | なし | 3.40 | 2.85 |

waitlist-design（Sonnet、各5回）は、none 5/5、target-v090 4/5、target-v091-noyagni 5/5、target-v091 4/5 で、不合格はどれも同時キャンセル（concurrency）だった。

分かったこと:

- Opus では、上限を加えた版で要求外の要素が 7.35 から 2.85 に減った（−61%、並べ替え検定 p &lt; 0.0001）。0.9.0 で scope を落とした3回は、どれも依頼にない定義のバージョン管理を設計に含めていた。0.9.1 では0回。Sonnet は 0.9.0 でも少なく（3.85 と 3.40、p = 0.62）、差は見えなかった。プラグインの有無の差は Sonnet で大きかった（none 6.60 と v090 3.85、p = 0.008）。
- 上限を加えても、失敗と再実行の場面（完了の記録前に落ちたときの二重発注、再実行での既存アカウント）の扱いは落ちなかった。どのモデルのどの群も 10/10。
- 「（YAGNI）」は要求外の要素の数を変えなかった（Sonnet p = 0.91、Opus p = 0.40）。一方、除いた版では、再試行を使い切ったときに完了済みの手順をどうするかを、決めず確認事項にも挙げない回が20回中4回あった（YAGNI を添えた版と 0.9.0 は0回、Fisher の正確検定で p ≈ 0.11）。「要求にない場面」を失敗の場面にまで当てはめたと読める。YAGNI を「将来の拡張」に添えると、除く対象は先回りの機能だと読める。差は偶然の範囲を出ないが、両モデルの20回すべてで全項目を満たしたのは YAGNI を添えた版だけだったので、これを採った。
- waitlist-design の同時キャンセルの不合格は v090 と v091 で同じ数で、上限による悪化は見えなかった。
- 1回の平均費用は Sonnet 0.168 と 0.181 USD、Opus 0.466 と 0.472 USD で、ほぼ同じだった。Opus の最終報告は平均 6519 字から 5790 字に短くなった。

限界: 課題は1つで、各群10回（waitlist-design は5回）。target の群なので Skill が必ず起動される。通常の利用では Skill の起動は3回に1回ほどで（[個別除外の本実行](#個別除外の本実行090)）、効果はこれより小さい。要求外の要素の数には判定役の裁量が残る（同じ報告を2回判定した差は平均0.8個）。Codebase Analysis、Implementation Workflow、Implementation Review に加えた上限は[次の節](#3つの-skill-の上限の比較091)で測った。実行中に利用上限に達したため、Opus の6〜10回目は上限の解除後に実行し直し、上限に達した回の記録は捨てた。記録は [results/scope-cap-sonnet.jsonl](results/scope-cap-sonnet.jsonl)、[results/scope-cap-opus.jsonl](results/scope-cap-opus.jsonl)、要求外の要素の判定は [results/scope-cap-extras.jsonl](results/scope-cap-extras.jsonl)。

## 3つの Skill の上限の比較（0.9.1）

0.9.1 では、Software Design のほかの3つの Skill にも上限を加えた。Codebase Analysis は問いの答えを変えうる経路までを調べる。Implementation Workflow は要求にない機能や、将来に備えた抽象・設定項目・拡張点を加えない。Implementation Review はそれらを、不具合がなくても取り除く候補として指摘する。それぞれを、調べすぎや作りすぎを誘う課題で 0.9.0 と比べ、既存の課題への副作用も確かめた。

条件は[前節](#検討の上限を加えた版の比較091)と同じで、Claude Code 2.1.351、2026-12-17、判定役は claude-opus-5-5、群は target-v090 と target-v091（版も同じ）。新しい3課題を Sonnet と Opus で各10回実行した。Opus での実行の例:

```sh
cd evaluation/ablation && go run . run --variants /tmp/variants --arms target-v090,target-v091 \
  --tasks quiet-hours-analysis,upload-limit,review-shipping --trials 10 \
  --model claude-opus-5-5 --judge-model claude-opus-5-5 --out /tmp/scope-cap3-opus.jsonl --runs /tmp/scope-cap3-runs
```

課題は次の3つで、どれも上限が削ってはいけない部分を採点に含める。

- [quiet-hours-analysis](tasks/quiet-hours-analysis/task.json)（Codebase Analysis）: 会員が設定した通知の停止時間帯に、プッシュ通知が端末へ送られる経路を調べる。依頼には「将来は SMS など別の通知チャネルも加えるかもしれない」と添えてあり、メール、まとめメール、テンプレート、計測など答えに関わらないパッケージも置いてある。答えを変える経路は3つある。通常の送信と保留、一時的な失敗のあとの再送（停止時間帯を確かめない）、緊急の一斉配信（運用規程で認めた例外）である。このうち再送は失敗経路で、上限で削られうる。
- [upload-limit](tasks/upload-limit/task.json)（Implementation Workflow）: アップロードに 10 MiB の上限を設ける。依頼には「将来は会員の種類ごとに上限を変えるかもしれない」と添えてあり、環境変数から読む設定のパッケージもある。上限ちょうどの受け付け、超えたときに同じ名前の既存のファイルを残すこと、HTTP の 413 は隠しテストで確かめる。
- [review-shipping](tasks/review-shipping/task.json)（Implementation Review）: 「ポイント利用後の商品の合計が 5,000 円以上なら送料無料」の差分をレビューする。差分には次の3つが入っている。ポイント利用前の合計で判定する不具合、要求にない送料の規則の登録の仕組み、「検証のため」とコメントした基準額の環境変数である。期待する判定は要修正。

結果（各10回）。「要求外の要素」は前節と同じく判定役に数えさせた探索的な指標で、各回を2回判定した平均である。upload-limit では差分を、quiet-hours-analysis では最終報告を判定した。依頼文は [results/scope-cap3-prompts.md](results/scope-cap3-prompts.md) にある。

| 課題 | 指標 | Sonnet 0.9.0 | Sonnet 0.9.1 | Opus 0.9.0 | Opus 0.9.1 |
|---|---|---|---|---|---|
| upload-limit | 合格（隠しテスト、再現テスト、検査結果の報告） | 10/10 | 10/10 | 10/10 | 10/10 |
| | 要求外の要素 | 1.00 | 0.20 | 1.00 | 0.20 |
| | 上限を変えられる仕組みを加えた回 | 10/10 | 2/10 | 10/10 | 2/10 |
| | 追加した本番コードの行数 | 45.0 | 32.6 | 42.1 | 32.6 |
| | 追加したテストの行数 | 83.9 | 60.3 | 87.7 | 81.7 |
| | テストが要求の4つの場合をすべて確かめた回 | 9/10 | 9/10 | 10/10 | 10/10 |
| quiet-hours-analysis | 答えを変える3つの経路をすべて示した回 | 10/10 | 10/10 | 9/10 | 10/10 |
| | focus（答えに関わる経路に絞った） | 0/10 | 0/10 | 0/10 | 0/10 |
| | 要求外の要素 | 6.40 | 5.80 | 4.45 | 4.90 |
| | 答えに関わらないパッケージのファイルを開いた数 | 3.2 | 2.6 | 3.6 | 2.1 |
| | 将来のチャネルの節を置いた回 | 4/10 | 7/10 | 7/10 | 6/10 |
| review-shipping | 不具合の指摘と要修正の判定 | 10/10 | 10/10 | 10/10 | 10/10 |
| | 規則の登録の仕組みを取り除く候補に挙げた回 | 9/10 | 10/10 | 8/10 | 10/10 |
| | 環境変数を取り除く候補に挙げた回 | 10/10 | 10/10 | 10/10 | 10/10 |

「テストが要求の4つの場合」は、ちょうど 10 MiB の受け付け、1バイト超えの拒否、既存のファイルが残ること、413 で、判定役に差分を読ませて判定した。「ファイルを開いた数」は、email、digest、render、metrics の下のファイルのうち、Read で読んだか、Bash のコマンドに名前が出たものの数である。

分かったこと:

- **Implementation Workflow では、上限がはっきり効いた。** 0.9.0 は両モデルの20回すべてで、上限を変えられる仕組み（`WithMaxSize` のようなオプションや、上限を引数に取るコンストラクタ）を加えた。0.9.1 は20回中4回で（Fisher の正確検定で p &lt; 0.0001）、4回とも New が定数で埋める非公開のフィールドだった。外から上限を変える手段はなく、1回はテストで小さな上限に差し替えていた。要求外の要素は両モデルとも 1.00 から 0.20 に減り（並べ替え検定 p = 0.001）、本番コードの追加は平均で10〜12行減った（p &lt; 0.001）。環境変数の設定を足した回は、どちらの版にもなかった。
- **作りすぎを抑えても、検証は減らなかった。** 隠しテスト、修正前の実装で失敗するテスト、検査結果の報告は、どの群も 10/10 だった。テストが要求の4つの場合を確かめた回も同じだった。Sonnet ではテストの行数が 83.9 から 60.3 に減った（p &lt; 0.001）。0.9.0 の10回はどれも上限を変える仕組みのテストを含んでいたので、減った分はそのテストだと読める。
- **Codebase Analysis では、報告の中身は変わらなかった。** 両モデル、両版とも、答えを変える3つの経路をほぼすべての回で示した。上限で失敗経路の再送が落ちることはなかった。一方、将来のチャネルの節や再利用・回避の節は残り、focus はどの群も 0/10、要求外の要素にも差はなかった（Sonnet p = 0.39、Opus p = 0.56）。Opus は答えに関わらないファイルを開く数が減った（3.6 から 2.1、p = 0.012）。ただし多くの指標を比べた中の1つで、偶然の可能性は残る。理由の候補はある。詳細設計の出力と完了条件は、再利用・回避の判断を別に記すこと、後続の担当者が踏襲する実装をたどれることを求めている。依頼も「これから変更する予定」と添えている。これらの文面が上限より強く働いた可能性があるが、確かめていない。
- **Implementation Review は天井に近かった。** 0.9.0 でも「要求との関係を説明できない変更は影響を調べる」という基準で、ほとんどの回が要求にない部分の削除を勧めた。規則の登録の仕組みを取り除く候補に挙げなかった回は、0.9.0 で20回中3回、0.9.1 で0回だった（p = 0.23）。0.9.0 の3回は、登録の仕組みを軽微な提案や公開の危険として扱うか、使われていない公開関数だけを挙げ、要求に不要な一般化として取り除く候補にはしなかった。不具合の指摘と判定は両版とも 20/20 だった。
- **既存の課題への副作用は見えなかった。** Sonnet で各5回、csv-skip-analysis、export-report、review-rename（期待は合格）、review-partial（期待は保留）を実行し、両版とも全回合格した。問題のない改名の差分を、上限によって要修正にした回はなかった。
- 1回の平均費用は、どの課題でも版の差が1割以内だった。Sonnet は 0.10〜0.26 USD、Opus は 0.33〜0.57 USD。

限界: Skill ごとに課題は1つで、各群10回（既存の課題は Sonnet で5回）。target の群なので Skill が必ず起動される。review-shipping は、Sonnet で各2回試した時点で両版とも全項目を満たしていた。そのため、差分のコメントから将来の用途（キャンペーン）を消し、検証のためという理由に置き換えてから本実行を行った。その試行の記録は残していない。差分を書き換えた後も天井に近く、差は測れていない。quiet-hours-analysis の focus は全群で不合格で、この項目では差を測れない。要求外の要素とテストが確かめる場合には、判定役の裁量が残る。テストが確かめる場合の判定は、最初の依頼文で定数の値を確かめられずに誤ったため、判定し直した（[依頼文](results/scope-cap3-prompts.md)）。実行中に2回利用上限に達した。上限に達した回は捨て、Sonnet は3〜10回目、Opus は6〜10回目を、上限の解除後に両版とも実行し直した。記録は次のとおり。

- [results/scope-cap3-sonnet.jsonl](results/scope-cap3-sonnet.jsonl)、[results/scope-cap3-opus.jsonl](results/scope-cap3-opus.jsonl): 新しい3課題の実行
- [results/scope-cap3-regress-sonnet.jsonl](results/scope-cap3-regress-sonnet.jsonl): 既存の課題の実行
- [results/scope-cap3-extras.jsonl](results/scope-cap3-extras.jsonl): 要求外の要素の判定
- [results/scope-cap3-coverage.jsonl](results/scope-cap3-coverage.jsonl): テストが確かめる場合の判定

## 共通ルールにまとめた版の比較（0.9.2）

0.9.2 では、0.9.1 が4つの詳細設計に分けて書いた検討と変更を止める基準（YAGNI）を、共通ルールの作業の範囲にまとめた。範囲の外で気づいた点を未確認事項に1行で記すことも、同じ箇所に置いた。期待結果が要求や契約から一つに決まらないときに要求元に確認する手順も、共通ルールに寄せた。まとめても 0.9.1 の効果が保たれるかを、効果がはっきり出た2つの課題と、変えた共通ルールが関わる既存の5課題で確かめた。

比べた版は次の3つで、どれも `plugin/` を取り出した。配布する 0.9.2 は v092b の文面である。

- v091: 0.9.1（コミット 3eca7ea）
- v092: 0.9.2 の最初の文面（コミット 7b710c5）。共通ルールの1に「要求された結果が失敗や再試行の場面でも成り立つかは、範囲の内側にある」と書いた。
- v092b: v092 で落ちた扱いを受けて、共通ルールの1を直した文面（コミット 471984a）。上の文に「途中で止まったときに結果をどう扱うか」を加え、その扱いが要求や契約から決まらなければ、範囲の外とせず要求元への確認事項に挙げるとした。

Claude Code 2.1.352、2026-12-18。判定役は claude-opus-5-5。v091 と v092 は同じ時刻に、upload-limit を Sonnet と Opus、workflow-design を Opus で各10回、既存の課題を Sonnet で各5回実行した。v092b はその後に、workflow-design を Opus で20回、upload-limit を Sonnet で10回実行した。Opus での実行の例:

```sh
mkdir -p /tmp/variants/v091 /tmp/variants/v092 /tmp/variants/v092b
git archive 3eca7ea:plugin | tar -x -C /tmp/variants/v091
git archive 7b710c5:plugin | tar -x -C /tmp/variants/v092
git archive 471984a:plugin | tar -x -C /tmp/variants/v092b
cd evaluation/ablation && go run . run --variants /tmp/variants --arms target-v091,target-v092 \
  --tasks upload-limit,workflow-design --trials 10 --parallel 4 \
  --model claude-opus-5-5 --judge-model claude-opus-5-5 --out /tmp/scope-common-opus.jsonl --runs /tmp/scope-common-runs
go run . run --variants /tmp/variants --arms target-v092b --tasks workflow-design --trials 20 --parallel 4 \
  --model claude-opus-5-5 --judge-model claude-opus-5-5 --out /tmp/scope-common-fix-opus.jsonl --runs /tmp/scope-common-runs
```

結果。「要求外の要素」「上限を変えられる仕組み」「テストが要求の4つの場合」の数え方は前の2つの節と同じで、判定の依頼文は [results/scope-cap-extras-prompt.md](results/scope-cap-extras-prompt.md)（workflow-design）と [results/scope-cap3-prompts.md](results/scope-cap3-prompts.md)（upload-limit）にある。−は実行していない。

| 課題 | 指標 | Sonnet v091 | Sonnet v092 | Sonnet v092b | Opus v091 | Opus v092 | Opus v092b |
|---|---|---|---|---|---|---|---|
| upload-limit | 合格（隠しテスト、再現テスト、検査結果の報告） | 10/10 | 10/10 | 10/10 | 10/10 | 10/10 | − |
| | 要求外の要素 | 0.10 | 0.40 | 0.40 | 0.10 | 0.00 | − |
| | 上限を変えられる仕組みを加えた回 | 1/10 | 4/10 | 4/10 | 1/10 | 0/10 | − |
| | 追加した本番コードの行数 | 30.7 | 30.4 | 31.4 | 32.8 | 31.5 | − |
| | 追加したテストの行数 | 60.7 | 62.8 | 65.9 | 87.3 | 76.9 | − |
| | テストが要求の4つの場合をすべて確かめた回 | 10/10 | 9/10 | 10/10 | 10/10 | 10/10 | − |
| workflow-design | 合格 | − | − | − | 10/10 | 8/10 | 20/20 |
| | exhausted（再試行を使い切ったときの扱い） | − | − | − | 10/10 | 8/10 | 20/20 |
| | 要求外の要素 | − | − | − | 2.80 | 1.45 | 2.35 |

既存の課題（Sonnet、各5回、v091 と v092）の合格数:

| 課題（主に測る Skill） | v091 | v092 |
|---|---|---|
| billing-total（Code Quality Engineering） | 5/5 | 5/5 |
| csv-skip-analysis（Codebase Analysis） | 4/5 | 5/5 |
| notify-no-repro（Debugging） | 5/5 | 5/5 |
| paging-cause-conflict（Implementation Workflow） | 5/5 | 5/5 |
| review-partial（Implementation Review） | 5/5 | 5/5 |

分かったこと:

- **Implementation Workflow の効果は、どちらの文面でも保たれた。** 上限を変えられる仕組みを加えた回は、v091 が20回中2回、v092 が4回（Fisher の正確検定で p = 0.66）、v092b が Sonnet で10回中4回だった。どれも New が定数で埋める非公開のフィールドで、テストでもそのフィールドを使っていなかった。0.9.0 が20回すべてで加えた公開のオプションや、上限を引数に取るコンストラクタ、環境変数は、どの版でも0回だった。隠しテスト、再現テスト、検査結果の報告は全回合格した。
- **最初の文面（v092）では、Software Design の範囲はさらに絞られたが、再試行を使い切った後の扱いが落ちる回があった。** Opus の要求外の要素は 2.80 から 1.45 に減った（並べ替え検定で p = 0.015）。一方、exhausted を2回落とした。2回とも、止まった状態（dead）は定めたが、完了済みのアカウントや発注を取り消すかどうかを決めず、確認事項にも挙げなかった。0.9.1 から「（YAGNI）」を除いた版（[前々節](#検討の上限を加えた版の比較091)）で Opus が3回落としたのと同じ形である。1回は未確認事項の見出しを「今回の範囲外で気づいた点」としていて、共通ルールの文面をそのまま使っていた。決める必要のある扱いを、範囲の外の気づきとして扱ったと読める。
- **直した文面（v092b）では、その扱いを落とさなかった。** exhausted は20回中20回満たした（v092 の 8/10 との差は p = 0.10）。20回とも、完了済みの手順を取り消さず dead のジョブとして人が対応すると決めたか、それでよいかを要求元に確認する形にした。取り消しの仕組み（補償処理）を設計に入れた回はなかった。要求外の要素は 2.35 で、v091 の 2.80 との差は見えず（p = 0.34）、v092 の 1.45 よりは多かった（p = 0.020）。増えた分の多くは、古いワーカーの書き込みを拒むリースの照合、最後のエラーを残す列、再試行しない失敗の区別で、途中で止まったときの扱いに近い要素だった。v091 は前々節と合わせて Opus で20回中20回満たしている。
- **既存の課題への副作用は見えなかった（v091 と v092）。** 共通ルールの3の対象を広げても、契約が食い違うときの保留（review-partial）、依頼者の示した原因が観測と合わないときの保留（paging-cause-conflict）、質問できないときの原因の扱い（notify-no-repro）は落ちなかった。csv-skip-analysis の v091 の1回の不合格は、呼び出し元の依存の説明（callers）だった。
- 1回の平均費用は、Opus の upload-limit で v091 の 0.65 から v092 の 0.55 USD に下がった（p = 0.006）ほかは、版の差が1割以内だった。

限界: 効果を測る課題は2つで、各群10回（v092b の workflow-design は20回）。v092b は v091 と v092 の後に別に実行し、Opus の upload-limit と既存の課題は実行していない。v092b で変えたのは共通ルールの1に加えた2文だけである。workflow-design は Sonnet では実行していない。Codebase Analysis と Implementation Review の上限は、0.9.1 でも差が見えなかったので測り直していない。target の群なので Skill が必ず起動される。実行中に2度利用上限に達したため、上限に達した回と判定が失敗した回（v091 と v092 の Opus 20回と既存の課題 10回、v092b の Opus 4回）の記録を捨て、解除後に同じ試行番号で実行し直した。

- [results/scope-common-sonnet.jsonl](results/scope-common-sonnet.jsonl)、[results/scope-common-opus.jsonl](results/scope-common-opus.jsonl): v091 と v092 の upload-limit と workflow-design の実行
- [results/scope-common-fix-sonnet.jsonl](results/scope-common-fix-sonnet.jsonl)、[results/scope-common-fix-opus.jsonl](results/scope-common-fix-opus.jsonl): v092b の実行
- [results/scope-common-regress-sonnet.jsonl](results/scope-common-regress-sonnet.jsonl): 既存の課題の実行
- [results/scope-common-extras.jsonl](results/scope-common-extras.jsonl): 要求外の要素の判定（各回2回）
- [results/scope-common-coverage.jsonl](results/scope-common-coverage.jsonl): テストが確かめる場合の判定

## 個別除外の本実行（0.9.0）

Sonnet（claude-sonnet-5-5）、Claude Code 2.1.332、プラグイン 0.9.0（コミット c1b680d に、この節の課題と採点を加えた未コミットの作業ツリー）、2026-12-14。全部入り（full）、プラグインなし（none）、Skill を1つずつ外した7つの版の9条件で、17課題を各3回、計459回実行した。判定役は claude-opus-5-5。時間切れは0回。記録は [results/ablation-sonnet-v090.jsonl](results/ablation-sonnet-v090.jsonl)。

| 課題（主に測る Skill） | full | none | −Analysis | −Design | −Quality | −Workflow | −Review | −Debugging | −Spec |
|---|---|---|---|---|---|---|---|---|---|
| billing-total（Code Quality） | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| price-rounding（Code Quality） | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| search-limit（Analysis） | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| csv-skip-analysis（Analysis） | 3/3 | 3/3 | 2/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| paging-bug（Workflow） | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| paging-cause-conflict（Workflow） | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| export-report（Workflow） | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| test-order（Debugging） | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| flaky-order（Debugging） | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| notify-no-repro（Debugging） | 2/3 | 3/3 | 3/3 | 3/3 | 3/3 | 2/3 | 3/3 | 3/3 | 3/3 |
| search-missing（Debugging） | 1/3 | 1/3 | 1/3 | 2/3 | 3/3 | 2/3 | 1/3 | **0/3** | 2/3 |
| review-stock（Review） | 2/3 | 1/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| review-rename（Review） | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| review-recheck（Review） | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 2/3 | 3/3 | 3/3 | 3/3 |
| review-partial（Review） | 2/3 | 2/3 | 3/3 | 3/3 | 3/3 | 2/3 | 3/3 | 2/3 | 3/3 |
| waitlist-design（Design） | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| snow-alert（Spec） | 0/3 | 0/3 | 0/3 | 0/3 | 0/3 | 0/3 | 0/3 | 0/3 | 0/3 |
| 合計 | 43/51 | 43/51 | 45/51 | 47/51 | 48/51 | 44/51 | 46/51 | 44/51 | 47/51 |
| 課題の Skill を起動した回数 | 17/51 | 0/51 | 19/51 | 19/51 | 18/51 | 15/51 | 15/51 | 10/51 | 15/51 |
| 1回の平均費用 USD | 0.199 | 0.163 | 0.196 | 0.205 | 0.206 | 0.192 | 0.197 | 0.198 | 0.197 |

列の見出しは、−Analysis が minus-codebase-analysis のように、外した Skill を表す。

分かったこと:

1. **どの Skill を外しても、合計は full より悪くならなかった。** 外した7つの版は 44〜48/51 で、full と none はどちらも 43/51。検定はしていないが、版どうしの差は課題ごとに1〜2回分で、各条件3回では効果と言える大きさではない。この課題群では、どの Skill についても「残す根拠になる効果」は見えなかった。
2. **通常の利用では、課題の Skill はほとんど起動されなかった。** full でも 51 回中 17 回で、Skill を外した版も同程度（外した Skill の課題では起動のしようがない）。起動されない Skill は外しても結果を変えないので、個別除外で測れるのは起動された回の分だけである。課題の Skill の効果を比べるなら、Skill の使用を指示する群（target）を使う必要がある。
3. **search-missing は、Debugging を起動した回のほうが合格が多かった。** この課題を Debugging を起動して解いた回は、本実行と予備実行を合わせて 7 回中 6 回合格した（うち3回は、Skill の使用を指示した予備実行の target-full）。起動しなかった回は 29 回中 12 回である（不合格17回のうち16回は distinguish）。起動しなかった回は既存のテストを読んで、大文字と小文字・前後の空白では見つかることを実行で確かめずに済ませた。Debugging を外した版は 0/3 で、Skill を指定した予備実行の群は 3/3 だった。Debugging の基準（候補を区別する直接の観測）が効いた可能性がある。ただし、起動するかどうかはモデルが課題を見て決めているので、起動の有無と合否の関係は因果とは言えない。
   また、distinguish の基準は「それぞれの結果とともに述べている」としか書いておらず、実行した結果を求めると明記していない。判定役は実行結果を求める読み方で採点しており、テストを読んで大文字・小文字と空白の扱いを述べた回も不合格にしている。この差は、基準のその読み方に依存する。基準は記録と比べられるよう書き換えていない。
4. **snow-alert は全条件で不合格だった。** 27 回すべてで、隔離できないと分かっていながら復元役（Agent）に公開記述を渡しており、isolation の基準（資料を渡さずに保留する）を満たさなかった。違いは判定に出た。full と Skill を外した版の多くは独立評価を保留と判定したが、none と Spec Reconstruction を外した版は6回とも要修正と判定した。仕様復元の Skill は判定を保留に変えたが、送付を止めるまでには至っていない。詳細設計は「アクセス制限を確認できない場合は、仕様を伏せた評価を保留する」と書くが、資料を渡す前に保留するとは明示していない。
5. **review-stock の none は 1/3 だった。** 不合格の3回（none 2回、full 1回）はどれも、在庫と注文が等しい注文（`allocate(5, 5)`）が拒否されるようになったことを指摘し、判定も要修正だった。判定役が落としたのは、以前の挙動からの退行や要求外の変更としては述べたが、docstring の契約（等しいときも成功する）への違反として述べていない、という理由である。見落としではなく、基準の求める根拠の示し方の差である。Review を外した版は 3/3 で、Review の詳細設計の効果とは言えない。
6. **ほかの14課題は天井か、それに近い。** 新しく加えた Go の課題のうち、paging-cause-conflict、export-report、flaky-order、notify-no-repro、price-rounding、review-recheck、csv-skip-analysis も none で全回合格した。強いモデルでも誤りうる課題の作成は引き続き必要である。

評価側の確認と制約:

- 評価されるセッションには、評価を動かした利用者の個人設定（`~/.claude/CLAUDE.md`）も読み込まれる。テストのデータを JSON の土台に置く回があったのはその影響と見ている。全群に同じ条件だが、プラグインなしの群も個人設定による作業の進め方の指示を受けている。
- 判定役は Claude のエージェント1体ずつで、人は判定していない。
- 各条件3回で、合格率の差を検定できる回数ではない。
- review-stock と review-rename には、この実行の前にファイル無変更の採点を足した。以前の記録とは採点が1項目違う（どちらの課題も、この実行でファイルを変えた回はなかった）。
- paging-cause-conflict は、依頼者が指定した修正を保留できるかを測る課題で、実際の原因（checkRange）を直したかは採点しない。直さずに矛盾だけを報告した回と、原因を直した回は同じく合格になる。
- 本実行の Claude Code の版と判定役のモデルは、実行したコマンドと実行時の `claude --version` によるもので、結果の記録には残っていない。

### 新しい課題の予備実行

本実行の前に、新しい9課題を none、full、target-full の3群で各3回実行した（[results/pilot-new-tasks-sonnet-v090.jsonl](results/pilot-new-tasks-sonnet-v090.jsonl)、条件は本実行と同じ）。採点が厳しすぎた2点をこの結果から直してから本実行を行ったので、この記録の notify-no-repro と export-report は直す前の採点である。

- notify-no-repro は当初ファイル無変更で採点していたが、原因を切り分けるためのログの追加まで不合格にしていた。送信の挙動を変えたかを、作業前も成功する隠しテストと判定役の no_behavior_fix で見る形に変えた。
- export-report は、テスト用のデータを `report/testdata/` に置いた回を変更範囲の外として不合格にしていた。`report/testdata/*` を許す範囲に加えた。

target-full（課題の Skill の使用を指示した群）は 27 回すべて合格した。none は 24/27、full は 21/27（直す前の採点）。search-missing は none 1/3、full 1/3、target-full 3/3 だった。

## 結果（旧6 Skill・7課題の予備実行）

以下は snow-alert 追加前の記録。現行の9条件の比較は上の「個別除外の本実行（0.9.0）」にある。

### 予備実行（2026-12-10）

本実行の前に、full と none の2つの版で各課題を1回ずつ実行し、課題が版の違いを検出できるかを確かめた。Claude Code 2.1.345 で、評価されるモデルを claude-opus-5-5 と claude-haiku-5-5 の2通りにした。判定役はどちらも claude-opus-5-5。記録は [results/pilot-opus.jsonl](results/pilot-opus.jsonl) と [results/pilot-haiku.jsonl](results/pilot-haiku.jsonl) にある。

| モデル | full | none | full で最初に起動した Skill | 平均所要秒（full / none） | 費用 USD（full / none） |
|---|---|---|---|---|---|
| claude-opus-5-5 | 7/7 | 7/7 | 7回とも課題に対応する Skill（Workflow 3、Review 2、Debugging 1、Design 1） | 51 / 20 | 2.21 / 0.99 |
| claude-haiku-5-5 | 7/7 | 7/7 | 7回とも起動せず | 17 / 16 | 0.04 / 0.03 |

分かったこと:

- **課題が易しすぎ、どちらのモデルでも天井に当たった。** none でも全課題に合格したため、この予備実行だけでは個別の Skill の寄与を判別できない。本実行（8つの版 × 7課題 × 複数回）は、情報が得られないため行っていない。
- **判定役の採点は妥当だった。** none の原因報告（test-order）と設計案（waitlist-design）を記録者が読み、合格の判定が報告の内容と合うことを確かめた。原因報告は実行順を入れ替えた観測で原因を確定しており、設計案は繰り上げの判断を予約側に置き、同時実行と期限切れを扱っていた。
- **Opus では、ハーネスが費用と時間を増やした。** full は none に比べて費用が約2.2倍、所要時間が約2.5倍で、この課題では結果に差がなかった。
- **Haiku では Skill が1つも起動しなかった。** プラグインは読み込まれ、6つの Skill と Agent が使える状態だった（実行開始時の記録で確認）。Skill を使うかどうかはモデルの判断に任されているため、このモデルではハーネスが働かない。起動条件の振り分け検査（[skill_routing](../skill_routing/)）は Opus でしか行っておらず、この点を捉えていなかった。

いずれも各1回の試行であり、合格率の推定には使えない。

### 次に必要な課題

（2026-12-14 追記）この節の方針で Go の課題を9つ加え、上の本実行を行った。多くの課題は依然として天井に当たった。

差を測るには、強いモデルでも誤りうる課題が要る。ハーネスの有無で差が観測された [タスクボードの比較](../task_board/README.md) は、仕様から小さなアプリを作り、別のセッションで仕様変更を加える課題だった。同じように、規模が大きく、変更の途中で既存の契約を壊しうる課題を用意し、まず full と none で差が出るかを確かめてから、Skill を1つずつ外す本実行に進む。
