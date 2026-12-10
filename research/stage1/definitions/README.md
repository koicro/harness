# 判断の条件に渡す基準

| 条件 | 渡すもの |
|---|---|
| none | 基準を渡さない |
| prose | [prose.md](prose.md) |
| qdl | [qdl.yaml](qdl.yaml) と [examples.md](examples.md) |
| concepts | [concepts.yaml](concepts.yaml) の各概念の名前、定義、適用する場面 |
| qdl+concepts | qdl と concepts の両方 |

基準の文面は、品質の基準の持ち主が書いた記述を写したもので、例のコードは Go に移した。直すのは持ち主である。

qdl の条件は E1〜E3 を例として渡すので、E1〜E3 を種にした c01〜c04 の結果は、ほかの例と分けて集計する。

[concepts.yaml](concepts.yaml) は、段階 1 の判定で見つかった概念(ドメインモデリング、制約の漏洩、過剰)の定義である。例と反例は判断させる例そのものと持ち主の判定を含むので、モデルには渡さない。
