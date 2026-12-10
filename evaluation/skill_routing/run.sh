#!/usr/bin/env bash
# 依頼文ごとに新しい Claude Code セッションを開き、最初に起動した Skill を期待値と比べる。
# 使い方: run.sh <プラグインのディレクトリ> [依頼ごとの試行回数]
set -euo pipefail
plugin_dir=$(cd "${1:?plugin directory}" && pwd)
trials=${2:-1}
cases="$(cd "$(dirname "$0")" && pwd)/routing_cases.tsv"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git -C "$work" init -q

first_skill() {
  (cd "$work" && timeout 240 claude -p --plugin-dir "$plugin_dir" --max-turns 2 \
    --allowedTools Skill --disallowedTools Bash,Edit,Write,Agent \
    --output-format stream-json --verbose -- "$1" </dev/null 2>/dev/null) | python3 -c '
import json, sys
model, skill = "?", "(none)"
for line in sys.stdin:
    try:
        event = json.loads(line)
    except ValueError:
        continue
    if event.get("type") == "system" and event.get("subtype") == "init":
        model = event.get("model", "?")
    if event.get("type") == "assistant" and skill == "(none)":
        for block in event["message"].get("content", []):
            if block.get("type") == "tool_use" and block.get("name") == "Skill":
                skill = block["input"].get("skill", "?").split(":")[-1]
                break
print(model, skill)'
}

version=$(python3 -c 'import json, sys; print(json.load(open(sys.argv[1]))["version"])' "$plugin_dir/.claude-plugin/plugin.json")
commit=$(git -C "$plugin_dir" rev-parse --short HEAD 2>/dev/null || echo "not a git checkout")
if [ -n "$(git -C "$plugin_dir" status --porcelain -- . 2>/dev/null)" ]; then commit="$commit + uncommitted changes"; fi
cases_commit=$(git -C "$(dirname "$cases")" log -1 --format=%h -- "$cases" 2>/dev/null || echo "?")
if [ -n "$(git -C "$(dirname "$cases")" status --porcelain -- "$cases" 2>/dev/null)" ]; then cases_commit="$cases_commit + uncommitted changes"; fi
echo "Claude Code $(claude --version | cut -d" " -f1), plugin $version ($commit), cases $cases_commit, $(date -u +%Y-%m-%d)"
echo
echo "| 依頼文 | 期待 | 結果 | 一致 |"
echo "|---|---|---|---|"
failures=0
while IFS=$'\t' read -r prompt expected; do
  for _ in $(seq "$trials"); do
    read -r model actual < <(first_skill "$prompt")
    ok=yes; [ "$actual" = "$expected" ] || { ok=no; failures=$((failures + 1)); }
    echo "| $prompt | $expected | $actual | $ok |"
  done
done < "$cases"
echo
echo "model: $model, mismatches: $failures, Claude Code at end: $(claude --version | cut -d" " -f1)"
[ "$failures" -eq 0 ]
