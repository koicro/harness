package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Arms は群。順に、比べる基準、手順だけの対照、自分で見る、別の評価者が見る。
var Arms = []string{"baseline", "capture", "self", "independent"}

// Rubric は画面を見る観点。self の作業者と independent の評価者に同じものを渡す。
// ソフトウェア工学の原則を言い換えず、画面の評価に使われる語彙で書く。
const Rubric = `観点:
- 視覚的な階層: 何が主で何が従か。タイトル、メモ、操作が見分けられるか
- まとまり: 関係するものが近くにあり、関係しないものが離れているか
- 状態の見え方: 完了、ピン、保管、いま選んでいる一覧が、見て分かるか
- 次の操作: 追加、編集、保存、取り消しの方法が、説明なしに分かるか
- 一貫性: 同じ意味のものが同じ見た目か
- 崩れ: 長い文字列、狭い画面、タスクがないとき、検索で0件のときに、はみ出し、重なり、意味の分からない空白がないか`

// stateList は撮る状態を、依頼文に書く形で並べる。
func stateList() string {
	return "空の一覧、入力フォーム、複数のタスク、編集、検索で0件、保管の一覧"
}

// LoadTask は依頼（task_board の TASK.md）を読む。
func LoadTask() (string, error) {
	data, err := os.ReadFile(filepath.Join(Evaluation(), "task_board", "TASK.md"))
	return strings.TrimSpace(string(data)), err
}

// Goal は評価者に渡す依頼の目的。依頼の最初の2段落（自動操作用の data-testid の段落を除く）。
func Goal(task string) string {
	paragraphs := strings.Split(task, "\n\n")
	if len(paragraphs) > 2 {
		paragraphs = paragraphs[:2]
	}
	return strings.Join(paragraphs, "\n\n")
}

// StartPrompt は最初の実装の依頼。群に分ける前なので、すべての群に共通である。
func StartPrompt(task string) string { return task }

// FinishPrompt は群ごとの仕上げの依頼。issues は independent の評価者の指摘。
func FinishPrompt(arm, task, issues string) (string, error) {
	common := "このディレクトリの index.html（とそれが読むファイル）は、次の依頼に対する前の担当者の実装です。\n\n" +
		"<依頼>\n" + task + "\n</依頼>\n\n" +
		"依頼の機能と data-testid を保ったまま、利用者にとって見やすく使いやすい画面に仕上げてください。" +
		"外部のライブラリやサービスは使えません。終わったら、変えた点と、どう確かめたかを報告してください。"
	switch arm {
	case "baseline":
		return common, nil
	case "capture":
		return common + "\n\n終える前に、コマンド `board-capture` を実行してください。主要な画面状態（" + stateList() +
			"）を、広い画面と狭い画面で画像に書き出します。この作業では、書き出した画像を開くことはできません。" +
			"失敗した操作が出力されたら、報告に含めてください。", nil
	case "self":
		return common + "\n\nコマンド `board-capture` を実行すると、主要な画面状態（" + stateList() +
			"）を、広い画面と狭い画面で PNG に書き出し、そのパスを出力します。画像を Read で開いて実際の画面を見て、" +
			"下の観点で利用者がつまずく問題を挙げ、直してから撮り直して確かめてください。" +
			"描画した画面を見ずに、見た目を確かめたと報告しないでください。\n\n" + Rubric, nil
	case "independent":
		if strings.TrimSpace(issues) == "" {
			return "", fmt.Errorf("independent には評価者の指摘が要る")
		}
		return common + "\n\n別の評価者が、この実装の主要な画面状態（" + stateList() +
			"）を広い画面と狭い画面で撮った画像と、依頼の目的だけを見て、次の問題を挙げました。" +
			"評価者はコードを見ていません。妥当なものを直してください。この作業では画面の画像を撮ることはできません。\n\n" +
			"<評価者の指摘>\n" + strings.TrimSpace(issues) + "\n</評価者の指摘>", nil
	}
	return "", fmt.Errorf("知らない群: %s", arm)
}

// EvaluatorPrompt は independent の評価者への依頼。評価者のディレクトリには画像と states.md だけを置く。
func EvaluatorPrompt(task string) string {
	return "このディレクトリの PNG は、あるタスクボードの画面を撮ったものです。states.md に、" +
		"ファイル名の読み方と、各状態がどんな操作をした後かを書いてあります。\n\n" +
		"利用者は、この画面で次のことをしたいとします。\n\n<目的>\n" + Goal(task) + "\n</目的>\n\n" +
		"画像を Read ですべて開いて、下の観点で、利用者がつまずく問題を重いものから挙げてください。" +
		"各問題には、それが見えたファイル名と、どう直すとよいかを1行で添えてください。" +
		"良い点や点数は書かず、問題だけを書いてください。問題が見つからない観点は書かなくてかまいません。\n\n" + Rubric
}

// UsesCapture は、群の作業者が board-capture を使えるか。
func UsesCapture(arm string) bool { return arm == "capture" || arm == "self" }

// Digest は依頼文と筋書きのハッシュ（先頭 16 桁）。依頼文や撮る状態を変えたら、記録で分かるようにする。
func Digest(task string) string {
	h := sha256.New()
	fmt.Fprintln(h, StartPrompt(task))
	for _, arm := range Arms {
		prompt, _ := FinishPrompt(arm, task, "（指摘）")
		fmt.Fprintln(h, prompt)
	}
	fmt.Fprintln(h, EvaluatorPrompt(task))
	for _, step := range Scenario() {
		fmt.Fprintln(h, step.Shot, step.Action)
	}
	for _, vp := range Viewports {
		fmt.Fprintln(h, vp)
	}
	fmt.Fprint(h, helpers)
	return hex.EncodeToString(h.Sum(nil))[:16]
}
