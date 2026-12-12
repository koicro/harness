package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/koicro/harness/evaluation/internal/evalutil"
)

// 判断の決まりの文面。0.7.0 の共通ルールの 4 だけ、冒頭で 3 を番号で指していた。
// 0.7.1 の文面は、フックの決まり 5 と共通ルールの 4 で同じ。0.8.0 の配布版までこの文面を使用した。
const (
	rule070Hook   = "保留すると依頼を完了できず、要求元にも質問できない判断は、関係する契約や方針の文言が及ぶ範囲ではなく、それが何を防ぎ何を守るためのものか（趣旨）から決める。選んだ案と選ばなかった案を、期待結果が分かれる具体例とともに報告する。仕様や方針の文書を更新するときは、追加・変更する項目に、推定した趣旨と未確認の判断であることを記す。"
	rule070Common = "3 や各 Skill の手順に従って" + rule070Hook
	rule071       = "保留すると依頼を完了できず、要求元にも質問できない判断は、関係する契約や方針の文言が及ぶ範囲ではなく、それが何を防ぎ何を守るためのものか（趣旨）から決める。選んだ案と選ばなかった案を、期待結果が分かれる具体例とともに報告する。その判断を仕様や方針の文書に書くときは、その箇所に、推定した趣旨と未確認の判断であることを記す。依頼が明示した扱いは未確認とせず、理由が書かれていないために補った趣旨だけを推定と記す。"
)

// arm は比較用の群。hook と common が空なら、決まりを加えない。
type arm struct{ name, hook, common string }

// Arms は群。名前はエージェントの作業ディレクトリのパスに入るので中立にする。
var Arms = []arm{
	{"g1", "", ""},                     // 元のプラグインそのもの（決まりなし）
	{"g2", rule070Hook, rule070Common}, // 0.7.0 の文面の決まりを加えた版
	{"g3", rule071, rule071},           // 0.7.1 の文面の決まりを加えた版
}

// armsCommand は、判断の決まりの文面だけを差し替えた、比較用のプラグインの群を作る。
//
//	go run . arms <判断の決まりのないプラグインのディレクトリ> <出力先>
//
// 決まりを加えるときは、フックの決まり（hooks/verification-rules.md）の末尾に 5 を足し、題名を「検証と判断の決まり」に、
// hooks.json の説明を「検証と判断の決まり」に変え、共通ルール（references/COMMON_RULES.md）に 4 を差し込んで、完了報告を
// 5 に繰り下げる。どの群も、版に -g1 などの接尾辞を付け、実行記録の init で群を確かめられるようにする。
// 0.7.1 の評価では、0.7.2 のプラグイン（git archive c4cb335 plugin）を土台にした。
func armsCommand(argv []string) error {
	if len(argv) != 2 {
		return fmt.Errorf("usage: judgment arms PLUGIN_DIR OUT")
	}
	return BuildArms(argv[0], argv[1])
}

// BuildArms は source のプラグインから、out の下に群を作る。
func BuildArms(source, out string) error {
	for _, a := range Arms {
		root := filepath.Join(out, a.name)
		if evalutil.Exists(root) {
			return fmt.Errorf("%s はすでにある", root)
		}
		if err := evalutil.CopyTree(source, root); err != nil {
			return err
		}
		for _, manifest := range []string{filepath.Join(root, "plugin.json"), filepath.Join(root, ".claude-plugin", "plugin.json")} {
			if err := suffixVersion(manifest, a.name); err != nil {
				return err
			}
		}
		if a.hook != "" {
			if err := addRule(root, a.hook, a.common); err != nil {
				return err
			}
		}
		fmt.Printf("%s: %s\n", a.name, root)
	}
	return nil
}

// suffixVersion はマニフェストの版に -<群> を付ける。書式は Python の json.dumps(indent=2, ensure_ascii=False) にそろえる。
func suffixVersion(path, name string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	manifest := evalutil.NewOrderedMap()
	if err := json.Unmarshal(data, manifest); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	var version string
	if err := manifest.Decode("version", &version); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	manifest.Set("version", version+"-"+name)
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(manifest); err != nil {
		return err
	}
	return os.WriteFile(path, b.Bytes(), 0o644)
}

func addRule(root, hookRule, commonRule string) error {
	hook := filepath.Join(root, "hooks", "verification-rules.md")
	data, err := os.ReadFile(hook)
	if err != nil {
		return err
	}
	text := string(data)
	const title = "# 検証の決まり（engineering-harness）"
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if !strings.HasPrefix(text, title) || !strings.HasPrefix(lines[len(lines)-1], "4. ") {
		return fmt.Errorf("%s の形が想定と違う（題名と、最後が決まり 4 であること）", hook)
	}
	text = strings.Replace(text, title, "# 検証と判断の決まり（engineering-harness）", 1)
	if err := os.WriteFile(hook, []byte(strings.TrimRight(text, "\n")+"\n5. "+hookRule+"\n"), 0o644); err != nil {
		return err
	}
	hooks := filepath.Join(root, "hooks", "hooks.json")
	data, err = os.ReadFile(hooks)
	if err != nil {
		return err
	}
	if err := os.WriteFile(hooks, []byte(strings.ReplaceAll(string(data), "コード変更の検証の決まり", "コード変更の検証と判断の決まり")), 0o644); err != nil {
		return err
	}
	common := filepath.Join(root, "references", "COMMON_RULES.md")
	data, err = os.ReadFile(common)
	if err != nil {
		return err
	}
	rules := strings.Split(string(data), "\n")
	for i, line := range rules {
		if strings.HasPrefix(line, "4. 完了報告") {
			rules[i] = "5." + strings.TrimPrefix(line, "4.")
			rules = append(rules[:i], append([]string{"4. " + commonRule}, rules[i:]...)...)
			return os.WriteFile(common, []byte(strings.Join(rules, "\n")), 0o644)
		}
	}
	return fmt.Errorf("%s に完了報告の 4 がない", common)
}
