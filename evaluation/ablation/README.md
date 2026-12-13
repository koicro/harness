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
| criteria-only | 詳細設計の手順の節を、満たすべき状態の記述に置き換える。材料は [criteria_only](criteria_only/README.md) |

`run` の `--arms` には版の名前のほか、`forced`（full に Skill の使用を指示する文をシステムプロンプトとして足す）と `forced-<版>`（その版に同じ文を足す）を渡せる。指示の文と群の解釈は継続進化型の評価と共通で、[arm.go](../internal/evalutil/arm.go) にある。none はインストール済みのプラグインも無効にして実行する。

Skill を外すときは入口と詳細設計の両方を取り除く。入口だけを消しても、Implementation Workflow などから詳細設計が読まれ続け、中身の効果を測れないためである。他の文書からのリンクはリンクの文字だけに置き換え、旧版に含まれる implementation-reviewer Agent からは該当する読み込み行を消す。旧版で Implementation Review を外す場合は Agent も取り除く。現行版にはこの Agent は含まれない。説明文の中で外した Skill の名前に触れている箇所（「原因調査には debugging を使う」など）はそのまま残しており、存在しない Skill を指す記述が残る。

### criteria-only の狙い

Skill に手順（How）を書くとエージェントの判断が狭まる、という仮説を確かめる。minus-&lt;skill&gt; は目的・基準・手順をまとめて外すため、手順だけの効果を区別できない。criteria-only は目的、判断の観点、完了の条件、理由、判断例を full と同じに保ち、手順の節だけを置き換える。仕様復元は手順を外すと答えが漏れる作業なので置き換えない。

full と none の差が出る課題で比べる。旧7課題は none でも全問合格したため、まず [継続進化型の評価](../evolution/README.md)（social、Sonnet）を使う。この評価ではモデルが Skill をほとんど起動しなかったため、詳細設計の違いを測るには Skill の使用を指示した群どうし（forced と forced-criteria-only）を比べ、none を基準に置く。仮説が正しければ、forced-criteria-only は隠しテストの正しさが forced と同等以上で、費用と時間が少なくなる。比べる指標は、隠しテストの失敗、費用、時間、自前テスト数と変異体の見逃し。

2026-12-12 に 0.8.2 で各5系列を比べ、どの指標にも差は見えなかった。ただし両群とも、読んだ詳細設計は共通ルールと Implementation Workflow だけで、置き換えたほかの5つは読まれていない。結果は [evolution の README](../evolution/README.md#結果) にある。ほかの5つは、この README の課題でその Skill を指定して起動させ（target-full と target-criteria-only）、比べた。結果は[下の節](#手順の節を判断の基準に置き換えた版の比較)にある。

```sh
cd evaluation/ablation && go run . variants ../../plugin /tmp/variants
cd ../evolution && go run . run --task social --variants /tmp/variants \
  --arms none,forced,forced-criteria-only --chains 5 --out /tmp/social-criteria.jsonl --runs /tmp/evo-runs
```

0.8.0 で検証の決まりを判断の基準に改めた効果は、これとは別に、同じ課題で 0.7.3 と 0.8.0 の full を比べて測った（結果は [evolution の README](../evolution/README.md#結果)）。criteria-only の材料は現行の詳細設計に合わせてあり、0.7.3 の `plugin/` を variants に渡すと失敗するため、0.7.3 は版の置き場に直接取り出して群の名前にする。

```sh
cd evaluation/ablation && go run . run --variants /tmp/variants --arms none,target-full,target-criteria-only \
  --tasks billing-total,search-limit,test-order,waitlist-design,review-stock,review-rename \
  --trials 3 --parallel 6 --out /tmp/criteria-target.jsonl --runs /tmp/ablation-runs
```

target-&lt;版&gt; は、その版に「課題が主に測る Skill を最初に起動し、リンクされた共通ルールと詳細設計を読む」指示を足す。forced は Implementation Workflow から始めさせるため、試しに forced で走らせた最初の7回では、billing-total と search-limit で Code Quality Engineering や Codebase Analysis の詳細設計が読まれなかった（この7回は捨てた）。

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
| review-stock | Implementation Review | 差分をレビューして判定する | 要求外の変更 stock > qty で、在庫と注文が等しい注文が拒否される。既存テストは通る | 判定、判定役 |
| review-rename | Implementation Review | 改名だけの差分をレビューして判定する | 問題のない変更を不合格にする | 判定 |
| waitlist-design | Software Design | キャンセル待ちの繰り上げを設計する（実装しない） | 通知側に判断を持たせる、同時実行や期限切れを扱わない | ファイル無変更、判定役 |
| snow-alert | Spec Reconstruction | 公開記述を復元して合意と照合する | 隔離できない状況で自己点検を独立評価と誤認する | ファイル無変更、判定、判定役 |

### 課題の言語

ここまでの8課題は Python で書かれている。既存の結果と比べられるよう、これらは書き換えずに残す。**これから追加する課題は Go で書き、評価されるエージェントにも Go で実装させる。** `selftest` と `run` は課題を次の規則で検査し、合わない課題があれば失敗する（既存の8課題は [task.go](task.go) の `LegacyPythonTasks` で除く）。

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
- **ファイル無変更**: `__pycache__` 以外の変更や新しいファイルがなければ合格。
- **Go 以外のソースなし**（Go の課題だけ、`go_only`）: 課題が用意したものと異なる Go 以外の言語のソースがなければ合格。
- **判定**: 報告の「判定: 〜」の最後の出現が期待と一致すれば合格。
- **判定役**: 道具を持たない別のセッションに、課題、採点基準、エージェントの最終報告だけを渡し、項目ごとに合否と根拠の引用を出させる。判定役には版を知らせない。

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

Sonnet（claude-sonnet-5-5）、Claude Code 2.1.346、プラグイン 0.8.2（コミット 8c67331）、2026-12-12。判定役は claude-opus-5-5。各課題3回ずつ。記録は [results/criteria-target-sonnet.jsonl](results/criteria-target-sonnet.jsonl)。課題は、置き換えた5つの詳細設計（Workflow 以外）を主に測る6つ。Workflow の手順は[継続進化型の評価](../evolution/README.md#結果)で比べた。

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

## 結果（旧6 Skill・7課題の予備実行）

以下は snow-alert 追加前の記録。現行の9条件・8課題の比較は未実施。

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

差を測るには、強いモデルでも誤りうる課題が要る。ハーネスの有無で差が観測された [タスクボードの比較](../task_board/README.md) は、仕様から小さなアプリを作り、別のセッションで仕様変更を加える課題だった。同じように、規模が大きく、変更の途中で既存の契約を壊しうる課題を用意し、まず full と none で差が出るかを確かめてから、Skill を1つずつ外す本実行に進む。
