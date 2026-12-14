#!/usr/bin/env bash
# 依頼文ごとに新しい Claude Code セッションを開き、最初に起動した Skill を期待値と比べる。
# 期待値が (none) の依頼では、このプラグインの Skill が起動しないことを期待する。
# 使い方: run.sh <プラグインのディレクトリ> [依頼ごとの試行回数]
set -euo pipefail
plugin_dir=$(cd "${1:?plugin directory}" && pwd)
trials=${2:-1}
[[ $trials =~ ^[1-9][0-9]*$ ]] || { echo "試行回数には正の整数を指定してください" >&2; exit 2; }
command -v claude >/dev/null || { echo "Claude Code が見つかりません" >&2; exit 2; }
cases="$(cd "$(dirname "$0")" && pwd)/routing_cases.tsv"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git init -q "$work/repo"

first_skill() {
  local code=0
  (cd "$work/repo" && timeout 240 claude -p --plugin-dir "$plugin_dir" --max-turns 2 \
    --allowedTools Skill --disallowedTools Bash,Edit,Write,Agent \
    --output-format stream-json --verbose -- "$1" </dev/null) >"$work/events" 2>"$work/err" || code=$?
  python3 - "$work" "$code" <<'PYTHON'
import json, pathlib, re, sys
work, code = pathlib.Path(sys.argv[1]), int(sys.argv[2])
model, skill = "?", "(none)"
invalid = failed = observed = max_turns = False
diagnostics = [work.joinpath("err").read_text(errors="replace")]
for line in work.joinpath("events").read_text(errors="replace").splitlines():
    if not line.strip():
        continue
    try:
        event = json.loads(line)
        kind = event["type"]
        if kind == "system" and event.get("subtype") == "init":
            model = event.get("model") or "?"
        if kind == "assistant":
            for block in event["message"]["content"]:
                if block["type"] == "tool_use" and block["name"] == "Skill" and skill == "(none)":
                    name = block["input"]["skill"]
                    if not isinstance(name, str) or not name or any(c.isspace() for c in name):
                        raise ValueError()
                    skill = name
                    observed = True
        if kind == "result":
            observed = True
            # ターン数の上限で終わった試行は実行失敗に数えず、それまでに起動した最初の Skill（なければ (none)）で照合する。
            if event.get("subtype") == "error_max_turns":
                max_turns = True
            elif event.get("is_error") or event.get("subtype") != "success":
                failed = True
                diagnostics.append(line)
        if kind == "error" or event.get("error"):
            failed = True
            diagnostics.append(line)
    except (ValueError, TypeError, KeyError, AttributeError):
        invalid = True

if code == 124:
    state = "timeout"
elif failed or code and not (code == 1 and max_turns):
    auth = r"invalid[_ ]api[_ ]key|not logged in|authentication[_ ](?:failed|error|required)|please (?:run /login|log in)|unauthorized"
    state = "auth_error" if re.search(auth, " ".join(diagnostics), re.I) else "cli_error"
elif invalid or not observed:
    state = "parse_error"
else:
    state = "ok"
print(model, skill, code, state, sep="\t")
PYTHON
}

metadata=$(python3 -c 'import json, sys; p=json.load(open(sys.argv[1])); print(p["name"], p["version"])' "$plugin_dir/.claude-plugin/plugin.json")
read -r plugin version <<< "$metadata"
commit=$(git -C "$plugin_dir" rev-parse --short HEAD 2>/dev/null || echo "not a git checkout")
if [ -n "$(git -C "$plugin_dir" status --porcelain -- . 2>/dev/null)" ]; then commit="$commit + uncommitted changes"; fi
cases_commit=$(git -C "$(dirname "$cases")" log -1 --format=%h -- "$cases" 2>/dev/null || echo "?")
if [ -n "$(git -C "$(dirname "$cases")" status --porcelain -- "$cases" 2>/dev/null)" ]; then cases_commit="$cases_commit + uncommitted changes"; fi
echo "Claude Code $(claude --version | cut -d" " -f1), plugin $version ($commit), cases $cases_commit, $(date -u +%Y-%m-%d)"
echo
echo "| 依頼文 | 期待 | 最初の Skill | CLI 終了コード | 判定 |"
echo "|---|---|---|---|---|"
failures=0
errors=0
matches=0
model="?"
while IFS=$'\t' read -r prompt expected; do
  for _ in $(seq "$trials"); do
    result=$(first_skill "$prompt")
    IFS=$'\t' read -r model actual code state <<< "$result"
    # 期待が (none) の依頼は、このプラグインの Skill が起動しなければ一致とする。
    # 実行環境に入っている別のプラグインの Skill が起動しても、このプラグインの過剰な起動ではない。
    want="$plugin:$expected"
    if [[ $expected == "(none)" ]]; then want="(none)"; fi
    if [[ $state != ok ]]; then
      errors=$((errors + 1))
    elif [[ $expected == "(none)" && $actual == "$plugin:"* || $expected != "(none)" && $actual != "$want" ]]; then
      state=mismatch
      failures=$((failures + 1))
    else
      matches=$((matches + 1))
    fi
    echo "| $prompt | $want | $actual | $code | $state |"
  done
done < "$cases"
echo
echo "model: $model, matched: $matches/$((matches + failures)), mismatches: $failures, errors: $errors, Claude Code at end: $(claude --version | cut -d" " -f1)"
if (( errors || matches + failures == 0 )); then exit 2; fi
if (( failures )); then exit 1; fi
