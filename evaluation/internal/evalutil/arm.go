package evalutil

import "strings"

// ForcedPrompt は forced の群でシステムプロンプトに足す指示。
const ForcedPrompt = "このセッションでは engineering-harness プラグインの Skill を使って作業する。" +
	"コード変更の依頼は implementation-workflow Skill から始め、その指示に従って、" +
	"必要な Skill（codebase-analysis、software-design、code-quality-engineering、debugging、" +
	"implementation-review）を使う。"

// ArmVariant は群が使うプラグインの版と、Skill の使用を指示するかを返す。
// none は版なし、forced は full に指示を足し、forced-<版> はその版に指示を足す。
func ArmVariant(arm string) (variant string, forced bool) {
	switch {
	case arm == "none":
		return "", false
	case arm == "forced":
		return "full", true
	}
	if v, ok := strings.CutPrefix(arm, "forced-"); ok {
		return v, true
	}
	return arm, false
}
