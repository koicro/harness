// Command ablation は、Skill を1つずつ外した版で課題を解かせて採点する比較評価の道具。
//
// 使い方（evaluation/ablation で実行する。リポジトリのルートからは go -C evaluation/ablation ...）:
//
//	go run . selftest
//	    各課題が規則に合い、採点が作業前の状態で失敗し、参照解で合格することを確かめる。
//	go run . run --variants DIR --arms full,none,... --trials N --out FILE --runs DIR
//	    課題を実行して採点し、結果を JSONL に追記する。--tasks で課題を絞れる。
//	    群は版の名前のほか、none（プラグインなし）、forced（full に Skill の使用を指示する）、
//	    forced-<版>（その版に同じ指示を足す）を渡せる。
//	go run . variants PLUGIN OUT
//	    Skill を1つずつ外した版と、手順の節を判断の基準に置き換えた版（criteria-only）を作る。
//	go run . summarize FILE...
//	    run の結果を、課題と版ごとの合格数の表にする。
//	go run . compare-diff
//	    参照解の変更について、仕様復元に渡す差分の採り方を比べる。
//	go run . codex-arms
//	    各版で Codex が見つける Skill を、モデルを呼ばずに確かめる。
//
// 評価されるエージェントには、課題の workspace だけを、このリポジトリの外にある
// 作業用ディレクトリに写して渡す。隠しテスト、採点基準、参照解は渡さない。
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

var (
	// Here はこのディレクトリ（evaluation/ablation）、Tasks は課題の置き場。
	Here  = sourceDir()
	Tasks = filepath.Join(Here, "tasks")
	// Root はリポジトリのルート。
	Root = filepath.Dir(filepath.Dir(Here))
)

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

const usage = "usage: ablation {selftest|run|variants|summarize|compare-diff|codex-arms} [args]"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	args := os.Args[2:]
	var err error
	switch os.Args[1] {
	case "selftest":
		if Selftest(os.Stdout) > 0 {
			os.Exit(1)
		}
	case "run":
		err = runCommand(args)
	case "variants":
		err = variantsCommand(args)
	case "summarize":
		err = Summarize(os.Stdout, args)
	case "compare-diff":
		err = compareDiffCommand()
	case "codex-arms":
		err = codexArmsCommand()
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
