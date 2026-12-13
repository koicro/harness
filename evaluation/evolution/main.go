// Command evolution は、Rust のクレートを変更依頼の列で育てる連続実行の評価。
//
// 使い方（evaluation/evolution で実行する。リポジトリのルートからは go -C evaluation/evolution ...）:
//
//	go run . selftest --task TASK --work DIR
//	    参照実装で採点を検証する。依頼 K までの版は依頼 1..K の隠しテストに合格し、
//	    依頼 K の隠しテストは依頼 K−1 までの版（K=1 は種）で失敗することを確かめる。
//	go run . run --task TASK --variants DIR --arms none,full,forced --chains N --out FILE --runs DIR
//	    系列ごとに種（seed）から始め、依頼を1つずつ、記憶を持たない新しいセッションに渡す。
//	    各依頼の後でコミットし、それまでのすべての依頼の隠しテストで採点する。
//	go run . regrade --task TASK --runs DIR --input FILE --out FILE --work DIR
//	    記録済みの系列を、残した各依頼の版でいまの採点にかけ直す。
//	go run . mutants TASK DIR
//	    参照実装に典型的な誤りを1つずつ入れ（変異体）、狙った依頼の隠しテストが失敗することを確かめる。
//
// 課題は tasks/<TASK>/ にあり、task.json に依頼の数、データ生成、参照実装の feature を書く。
// エージェントに渡すのは作業中のリポジトリ（種から育てたもの）と依頼文だけで、
// 隠しテスト、データ生成プログラム、参照実装は渡さない。
//
// 群（arm）:
//
//	none           プラグインなし
//	full           プラグインあり。Skill を使うかはモデルが決める
//	forced         プラグインあり。Skill を使って作業するよう、システムプロンプトに常時の指示を足す
//	minus-<skill>  その Skill を外したプラグイン（evaluation/ablation の variants が作る）
//	procedure      詳細設計の判断の基準の節を、0.9.0 より前の手順の節に戻したプラグイン（同じく variants が作る）
//	forced-<版>    その版に forced と同じ指示を足す（例: forced-procedure）
//
// 採点:
//
//	hidden_stepK   依頼 K の隠しテスト（tests/ に写して cargo test --test で実行）。
//	               task.json の generators にある依頼の移行テストには、同じ系列の前の版が
//	               gen_stepN で保存したデータを DATA_FROM_STEPN で渡す。
//	own_tests      エージェント自身のテスト（cargo test）が通るか、テストの数。
//	clippy         cargo clippy --all-targets の警告数。
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Here はこのディレクトリ（evaluation/evolution）。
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

const usage = "usage: evolution {selftest|run|regrade|mutants} [args]"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	args := os.Args[2:]
	var failed bool
	var err error
	switch os.Args[1] {
	case "selftest":
		failed, err = selftestCommand(args)
	case "run":
		err = runCommand(args)
	case "regrade":
		err = regradeCommand(args)
	case "mutants":
		failed, err = mutantsCommand(args)
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if failed {
		os.Exit(1)
	}
}
