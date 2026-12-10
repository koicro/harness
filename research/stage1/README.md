# 段階 1 適合性テストと、モデル間の判断の比較

品質の意味の定義を渡したときに、モデルが本人と同じ判断をするか、判断が繰り返しとモデルの間でそろうかを測る。研究の全体は [研究計画](../QUALITY_CONCEPTS_RESEARCH_PLAN.md) にある。

## 置いてあるもの

| パス | 内容 |
|---|---|
| [cases.yaml](cases.yaml) | 20 の例。c01〜c10 は契約と転送の軸の例、h01〜h10 は基準なしでは持ち主と違う判断をしやすいと考えて足した例(set: hard)。対照の軸、モデルに渡す変更の文脈、期待する判断の案と理由、本人が決めた期待する判断 |
| cases/<ID>/before、after | 変更前と変更後の Go のコード。数量や金額、規則を型で表し、確かめる軸のほかはドメインモデリングをそろえた。[equiv_test.go](cases/equiv_test.go) が、公開の振る舞いが同じであることを確かめる。判断は文脈だけで決まる |
| [definitions](definitions/) | 判断の条件(none、prose、qdl、concepts、qdl+concepts)ごとにモデルに渡す基準 |
| cmd/judge | 例、条件、モデル、試行ごとに判断を頼み、`results/judgments.jsonl` に追記する |
| cmd/label | 例に持ち主の判断を付ける、手元のブラウザで使う画面。[判断を付ける](#判断を付ける)を見る |
| cmd/grade | 持ち主が理由を書いた例について、判断の理由が持ち主の理由と同じ根拠を挙げたかをモデルに評価させ、`results/grades.jsonl` に追記する |
| cmd/score | 記録を集計し、一致率、繰り返しの一致、Fleiss の κ、例ごとの判断の分布を Markdown で出す |

## 判断

モデルには、例ごとに変更前と変更後のコードを見せ、変更を採るかを次の 3 つのどれかで答えさせる。期待する判断も同じ 3 つで書く。

| 判断 | 意味 |
|---|---|
| adopt | 変更を採る。変更後のコードにする |
| reject | 変更を採らない。変更前のコードのままにする |
| hold | 判断を保留する。契約や変更の理由など、採るかを決める情報が足りない |

## 実行の前に本人が決めること

1. `cases.yaml` の各例の `proposed_expected`(AI が書いた案)を読み、期待する判断を `owner_expected: adopt` のように、adopt、reject、hold のどれかで書き足す。案と同じなら同じ値を書く。`owner_expected` がない例は、案を期待する判断として採点し、集計に「(案)」と出る。判断に理由を添えるときは `owner_reason` に、3 つの値に収まらない概念は `owner_tags` にタグの列で書く。手で書く代わりに、次の画面を使える
2. `definitions/prose.md`、`qdl.yaml`、`examples.md` を確かめる。持ち主が書いた記述を写したもので、`examples.md` の E1〜E3 のコードは、例と同じくドメインモデリングした Go に書き直した。E1〜E3 の推奨と回避の判断は元の記述のままである


## 判断を付ける

```sh
cd research/stage1
go run ./cmd/label
# http://127.0.0.1:8765 を開く
```

変更前と変更後のコードを左右に並べ、キーボードで判断、理由、タグを付ける。付けるたびに `cases.yaml` に書き戻すので、終えたら `git diff` で確かめてコミットする。書き戻すのは判断を変えた例の行だけで、注釈やほかの例は変えない。書く直前にファイルを読み直すので、ほかで `cases.yaml` を変えても消さない。

| キー | 操作 |
|---|---|
| `a` `r` `h` | adopt、reject、hold を付ける。大文字なら付けて次の例へ進む |
| `x` | 判断を消す |
| `j` `k`(`→` `←`) | 次の例、前の例 |
| `n` | 判断のない次の例 |
| `e` | 理由を書く。`Esc` か `Ctrl+Enter` で保存 |
| `t` | タグを足す。`Tab` で候補を補う |
| `1`〜`9` | これまでに使ったタグの n 番目を付ける、外す |
| `p` | AI の案(`proposed_*`)を見せる、隠す。案に引きずられないよう、既定では隠す |
| `u` | 直前の保存を取り消す |
| `?` | キー操作の一覧 |

例の項目は名前を問わず表示し、`cases/<ID>/before` と `after` の下のファイルを相対パスで組にして差分を出す。例の形が変わっても、`id` があれば読める。別のファイルに付けるときは `-cases <パス>`、ポートを変えるときは `-addr` を指定する。

## 実行

Go 1.24 以上と、サインイン済みの Claude Code が要る。Claude Code は空の一時ディレクトリで、ツールなし、セッションの保存なしで呼ぶ。

```sh
cd research/stage1
go test ./...
# 最初は 1 試行だけ行い、利用量を確かめる(30 回の判断)
go run ./cmd/judge -model claude:opus:high -trials 1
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
  -model claude:opus:xhigh -model claude:opus:max
```

- 利用量の上限に達したと Claude Code が返したら、その場で止まる。上限が戻ってから同じコマンドを実行すると、エラーなく終わった試行を飛ばして続きから再開する。`-max <回数>` で 1 回の実行の判断の数を制限できる
- 判断の数は、例の数 × 条件の数 × モデルの数 × 試行の数である。上の 5 つの effort で 3 試行なら 20 × 5 × 5 × 3 = 1,500 回
- `go run ./cmd/judge -dry-run -cases c06 -conditions prose` で、モデルに渡すプロンプトを確かめられる

## GPT や Gemini で比べる

`-model cmd:<名前>:<コマンド>` で、任意のコマンドを判断のモデルにできる。コマンドは、標準入力でプロンプトを受け取り、標準出力に `{"verdict": "adopt|reject|hold", "reason": "..."}` を書く。応答の JSON Schema は環境変数 `JUDGE_SCHEMA` で渡す。Codex CLI や Gemini CLI をこの形で包むスクリプトは、まだ書いておらず、動作も確かめていない。

## 既知の限界

- Pro のプランでは `--bare` を使えない(`--bare` は API キーの認証だけを使う)。そのため、利用者の `~/.claude/CLAUDE.md`、設定、プラグインの hook が判断に影響しうる。比べる条件の間では同じなので、条件の差の比較には影響しないが、絶対値は環境に依存する
- この環境では Claude Code にサインインしておらず、`claude` を呼ぶ部分は、出力の形を単体テストで確かめただけである。実際の呼び出しは、最初の 1 試行で確かめる
- 例は 20 件で、期待する判断の多くを当てても、定義が実コードで通用するかは分からない。それは段階 1.2 で実コードの例を足して確かめる
