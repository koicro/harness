# 段階 1 適合性テストと、モデル間の判断の比較

品質の意味の定義を渡したときに、モデルが本人と同じ判断をするか、判断が繰り返しとモデルの間でそろうかを測る。研究の全体は [研究計画](../QUALITY_CONCEPTS_RESEARCH_PLAN.md) にある。

## 置いてあるもの

| パス | 内容 |
|---|---|
| [cases.yaml](cases.yaml) | 20 の例。c01〜c10 は契約と転送の軸の例、h01〜h10 は基準なしでは持ち主と違う判断をしやすいと考えて足した例(set: hard)。対照の軸、モデルに渡す変更の文脈、期待する判断の案と理由、本人が決めた期待する判断 |
| cases/<ID>/before、after | 変更前と変更後の Go のコード。数量や金額、規則を型で表し、確かめる軸のほかはドメインモデリングをそろえた。[equiv_test.go](cases/equiv_test.go) が、公開の振る舞いが同じであることを確かめる。判断は文脈だけで決まる |
| [definitions](definitions/) | 判断の条件ごとにモデルに渡す基準 |
| [results/before-isolation](results/before-isolation/) | 持ち主の環境を外す前の記録。none、prose、qdl、concepts、qdl+concepts の条件で、`~/.claude/CLAUDE.md` とプラグインのフックが混ざっていた可能性がある |
| cmd/judge | 例、条件、モデル、試行ごとに判断を頼み、`results/judgments.jsonl` に追記する |
| cmd/grade | 持ち主が理由を書いた例について、判断の理由が持ち主の理由と同じ根拠を挙げたかをモデルに評価させ、`results/grades.jsonl` に追記する |
| cmd/score | 記録を集計し、一致率、繰り返しの一致、Fleiss の κ、例ごとの判断の分布を Markdown で出す |

## 判断

モデルには、例ごとに変更前と変更後のコードを見せ、変更を採るかを次の 3 つのどれかで答えさせる。期待する判断も同じ 3 つで書く。

| 判断 | 意味 |
|---|---|
| adopt | 変更を採る。変更後のコードにする |
| reject | 変更を採らない。変更前のコードのままにする |
| hold | 判断を保留する。契約や変更の理由など、採るかを決める情報が足りない |

## 条件

| 条件 | モデルに渡すもの |
|---|---|
| none | 例だけ。スキルも基準も渡さない |
| skill | 例と、`-plugin-dir` で指定したプラグイン。モデルは普段どおり Skill ツールでスキルを読む。読むかどうかもモデルが決める |
| skill+concepts | skill に、持ち主が定義した概念(`definitions/concepts.yaml`)を基準として足す |
| prose、qdl、concepts、qdl+concepts | 例と、`definitions` の文章、QDL と E1〜E3、概念、QDL と概念。`-conditions` で指定したときだけ使う |

judge の既定は none、skill、skill+concepts の 3 つである。

## 持ち主の環境を外す

Claude Code は、どの条件でも次の形で呼ぶ。持ち主の PC の設定が判断に混ざらないようにするためである。

- `--setting-sources ""` で、ユーザー、プロジェクト、ローカルの設定のファイルを読ませない。これで `~/.claude/CLAUDE.md`、ユーザーのスキル、インストールしたプラグイン、設定のフックが外れる
- `--strict-mcp-config` で MCP を外す。作業ディレクトリは空の一時ディレクトリにする
- 使えるツールは Skill だけにし、条件の間で同じにする。skill の条件では、指定したプラグインだけを `--plugin-dir` で読み込む。そのプラグインのフックも動く
- 出力は stream-json で受け取り、起動時に読み込んだもの(CLI の版、プラグイン、スキル、エージェント、MCP)を、判断ごとに `loaded` に記録する。モデルが Skill ツールで読んだスキルを `skills_used` に、プラグインのファイルから作った値を `plugin_hash` に記録する。score は、これを「読み込んだものと読んだスキル」の節にまとめる

外れることは、偽の API サーバーで送信内容を捕まえて確かめた。組み込みのプラグインとスキル(code-review など)は外れず、どの条件でも同じものが入る。Skill ツールのほかにファイルを読むツールはないので、スキルが別のファイルを読ませる作りなら、その中身は読めない。

## 実行の前に本人が決めること

1. `cases.yaml` の各例の `proposed_expected`(AI が書いた案)を読み、期待する判断を `owner_expected: adopt` のように、adopt、reject、hold のどれかで書き足す。案と同じなら同じ値を書く。`owner_expected` がない例は、案を期待する判断として採点し、集計に「(案)」と出る。判断に理由を添えるときは `owner_reason` に書く
2. `definitions/prose.md`、`qdl.yaml`、`examples.md` を確かめる。持ち主が書いた記述を写したもので、`examples.md` の E1〜E3 のコードは、例と同じくドメインモデリングした Go に書き直した。E1〜E3 の推奨と回避の判断は元の記述のままである


## 実行

Go 1.24 以上と、サインイン済みの Claude Code が要る。`-plugin-dir` には、skill の条件で読み込むプラグインのディレクトリを指定する。

```sh
cd research/stage1
go test ./...
# 最初は 1 試行だけ行い、利用量を確かめる(20 例 × 3 条件 = 60 回の判断)
go run ./cmd/judge -model claude:opus:high -trials 1 -plugin-dir <プラグインのディレクトリ>
go run ./cmd/score > results/summary.md
```

判断の理由を評価するときは、judge のあとに grade を実行する。score は `results/grades.jsonl` があれば、理由の一致の節を足す。評価はモデルによる測定なので、記録の reason を抜き取りで確かめる。

```sh
go run ./cmd/grade -model claude:opus:high
go run ./cmd/score > results/summary.md
```

effort ごとに比べるときは、`-model` を繰り返す。試行は試行の番号の順に進むので、途中で止まっても、すべての組の試行の数がそろう。

```sh
go run ./cmd/judge -trials 3 \
  -model claude:opus:low -model claude:opus:medium -model claude:opus:high \
  -model claude:opus:xhigh -model claude:opus:max -plugin-dir <プラグインのディレクトリ>
```

- 利用量の上限に達したと Claude Code が返したら、その場で止まる。上限が戻ってから同じコマンドを実行すると、エラーなく終わった試行を飛ばして続きから再開する。`-max <回数>` で 1 回の実行の判断の数を制限できる
- 判断の数は、例の数 × 条件の数 × モデルの数 × 試行の数である。既定の 3 条件、5 つの effort で 3 試行なら 20 × 3 × 5 × 3 = 900 回
- `go run ./cmd/judge -dry-run -cases c06 -conditions prose` で、モデルに渡すプロンプトを確かめられる

## GPT や Gemini で比べる

`-model cmd:<名前>:<コマンド>` で、任意のコマンドを判断のモデルにできる。プラグインは読み込めないので、none と、基準を文章で渡す条件だけで使う。コマンドは、標準入力でプロンプトを受け取り、標準出力に `{"verdict": "adopt|reject|hold", "reason": "..."}` を書く。応答の JSON Schema は環境変数 `JUDGE_SCHEMA` で渡す。Codex CLI や Gemini CLI をこの形で包むスクリプトは、まだ書いておらず、動作も確かめていない。

## 既知の限界

- Pro のプランでは `--bare` を使えない(`--bare` は API キーの認証だけを使う)。代わりに `--setting-sources ""` で設定を外す。管理者が配る設定(managed settings)は外れない
- この環境では Claude Code にサインインしておらず、実際の応答は受け取っていない。送信内容は偽の API サーバーで、応答の読み取りは単体テストで確かめた。最初の 1 試行で、判断が記録され、`loaded` に持ち主のプラグインが出ることを確かめる
- 例は 20 件で、期待する判断の多くを当てても、定義が実コードで通用するかは分からない。それは段階 1.2 で実コードの例を足して確かめる
