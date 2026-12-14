// Command visual は、画面を見て仕上げることの効果を、タスクボードの課題（evaluation/task_board/TASK.md）で測る。
//
// 1つの試行では、まず依頼を新しいセッションで1回実装させ（start）、その実装を群の数だけ写して、
// 群ごとに別の新しいセッションで仕上げさせる。群の違いは仕上げの依頼文と、使える道具だけである。
//
//	baseline     仕上げを頼むだけ
//	capture      board-capture で画面を書き出させるが、画像は開かせない（手順だけを踏む対照）
//	self         board-capture で書き出した画像を自分で見て、観点に沿って直させる
//	independent  コードを知らない別の評価者が画像だけを見て挙げた問題を渡して、直させる
//
// 使い方（evaluation で実行する。リポジトリのルートからは go -C evaluation run ./task_board/visual ...）:
//
//	go run ./task_board/visual capture WORKSPACE OUT
//	    WORKSPACE の index.html を筋書きどおりに操作し、各状態を2つの画面の幅で OUT に PNG で撮る。
//	go run ./task_board/visual selftest
//	    task_board の既存の提出物を撮り、すべての状態を操作の失敗なしに撮れることを確かめる。
//	go run ./task_board/visual run --trials N --out FILE --runs DIR [--arms baseline,capture,self,independent] \
//	    [--model sonnet] [--evaluator-model sonnet] [--plugin DIR] [--parallel 4] [--setting-sources project,local]
//	    試行ごとに start と各群を走らせ、最終版を撮り、機能の検査と計測をして記録（JSONL）に足す。
//	go run ./task_board/visual export --inputs FILE --runs DIR --dir OUT [--seed N]
//	    試行ごとに各群の最終版の画像を、群を伏せた記号（W、X、Y、Z）で並べて書き出す。対応は OUT/key.json。
//	go run ./task_board/visual summarize --inputs FILE --key OUT/key.json --judgments TSV
//	    判定（順位）と記録を合わせて、群ごとの結果と事前に決めた仮説の検定を出す。
//
// 設計と事前に決めた仮説は README.md にある。
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Here はこのディレクトリ（evaluation/task_board/visual）。
var Here = sourceDir()

func sourceDir() string {
	if _, file, _, ok := runtime.Caller(0); ok {
		if _, err := os.Stat(filepath.Join(filepath.Dir(file), "README.md")); err == nil {
			return filepath.Dir(file)
		}
	}
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	return filepath.Join(wd, "task_board", "visual")
}

// Evaluation は evaluation ディレクトリ。
func Evaluation() string { return filepath.Dir(filepath.Dir(Here)) }

const usage = "usage: visual {capture|selftest|run|export|summarize} [args]"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "capture":
		err = captureCommand(os.Args[2:])
	case "selftest":
		err = selftestCommand(os.Args[2:])
	case "run":
		err = runCommand(os.Args[2:])
	case "export":
		err = exportCommand(os.Args[2:])
	case "summarize":
		err = summarizeCommand(os.Args[2:], os.Stdout)
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
