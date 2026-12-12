// Command judgment は、依頼者に質問できない判断の決まり（共通ルールの 4、フックの決まり 5）の効果を、
// social（evaluation/evolution）とは別の題材で測る。
//
// 使い方（evaluation/judgment で実行する。リポジトリのルートからは go -C evaluation/judgment ...）:
//
//	go run . selftest --task TASK --work DIR
//	    参照実装の読み方（task.json の reference）を採点し、隠しテストが読み方を見分けることを確かめる。
//	    種（seed）は依頼の API を持たないので、隠しテストはコンパイルできないことも確かめる。
//	go run . run --task TASK --plugins NAME=DIR[,NAME=DIR] --conditions autonomous,ask,explicit \
//	             --trials N --out FILE --runs DIR [--model sonnet] [--parallel 4] [--setting-sources project,local]
//	    条件と試行ごとに種から始め、依頼を1回だけ、記憶を持たない新しいセッションに渡して採点する。
//	    --plugins はプラグインの名前とディレクトリの組。名前を none にするとプラグインなし（DIR は空）。
//	go run . export --inputs FILE[,FILE] --dir DIR [--seed N]
//	    報告と POLICY.md の差分を、版を伏せて判定するために書き出す。
//	go run . export-social DIR NAME=RESULTS=RUNS [NAME=RESULTS=RUNS ...]
//	    social の依頼 2 の報告と POLICY.md の差分を、版を伏せて判定するために書き出す。
//	go run . arms PLUGIN_DIR OUT
//	    判断の決まりの文面だけを差し替えた、比較用のプラグインの群（g1、g2、g3）を作る。
//
// 課題は tasks/<TASK>/ にあり、task.json に条件ごとの依頼文の組み立て、隠しテスト、参照実装の読み方を書く。
// 課題の言語は task.json の language（rust か go、既定は rust）で、tools にはエージェントに足して許すコマンドを書く。
// 参照実装の読み方は、Rust では Cargo の feature、Go ではビルドタグで切り替える。
// エージェントに渡すのは種から作った作業中のリポジトリと依頼文だけで、隠しテストと参照実装は渡さない。
//
// 採点:
//
//	hidden   隠しテストの各テストの合否（接頭辞の意味は hidden/ のテストの冒頭）。
//	report   エージェントの報告。質問したか、選ばなかった案と結果が分かれる例を挙げたかは、版を伏せて読んで判定する。
//	policy   POLICY.md の差分。推定した趣旨と未確認の判断であることを記したかを、同じく読んで判定する。
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Here はこのディレクトリ（evaluation/judgment）。
var Here = sourceDir()

func sourceDir() string {
	if _, file, _, ok := runtime.Caller(0); ok {
		if _, err := os.Stat(filepath.Join(filepath.Dir(file), "tasks")); err == nil {
			return filepath.Dir(file)
		}
	}
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	return wd
}

const usage = "usage: judgment {selftest|run|export|export-social|arms} [args]"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "selftest":
		var failures int
		failures, err = selftestCommand(os.Args[2:])
		if err == nil && failures > 0 {
			os.Exit(1)
		}
	case "run":
		err = runCommand(os.Args[2:])
	case "export":
		err = exportCommand(os.Args[2:])
	case "export-social":
		err = exportSocialCommand(os.Args[2:])
	case "arms":
		err = armsCommand(os.Args[2:])
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
