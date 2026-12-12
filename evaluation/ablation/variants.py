"""比較評価用に、Skill を1つずつ外したプラグインの版を作る。

使い方: python3 variants.py <plugin のディレクトリ> <出力先>

出力先に次の版を作る。none（プラグインなし）はディレクトリを作らない。
  full          元のプラグインそのもの
  minus-<skill> その Skill の入口（SKILL.md）と詳細設計を取り除いた版

Skill を外すときは、他の文書からその詳細設計へのリンクを、リンクの文字だけに
置き換える。リンク先がない状態でエージェントが読み込みに失敗すると、
Skill の有無とは別の差が生じるためである。implementation-reviewer Agent（0.5.0 で廃止）は、
読み込む文書が外れたらその行を消し、Implementation Review を外した版では
Agent ごと取り除く。説明文の中で外した Skill の名前に触れている箇所はそのまま残す。
"""
import re
import shutil
import sys
from pathlib import Path

REFERENCES = {
    "codebase-analysis": "CODEBASE_ANALYSIS.md",
    "software-design": "SOFTWARE_DESIGN.md",
    "code-quality-engineering": "CODE_QUALITY_ENGINEERING.md",
    "implementation-workflow": "IMPLEMENTATION_WORKFLOW.md",
    "implementation-review": "IMPLEMENTATION_REVIEW.md",
    "spec-reconstruction": "SPEC_RECONSTRUCTION.md",
    "debugging": "DEBUGGING.md",
}
REVIEWER_AGENT = Path("agents/implementation-reviewer.md")


def remove_skill(root: Path, skill: str) -> None:
    reference = REFERENCES[skill]
    shutil.rmtree(root / "skills" / skill)
    (root / "references" / reference).unlink()
    if skill == "implementation-review":
        (root / REVIEWER_AGENT).unlink(missing_ok=True)
    link = re.compile(r"\[([^\]]+)\]\((?:[./]*references/|)" + re.escape(reference) + r"\)")
    agent_line = re.compile(r"^.*\$\{CLAUDE_PLUGIN_ROOT\}/references/" + re.escape(reference) + r".*\n", re.M)
    for document in root.rglob("*.md"):
        text = document.read_text()
        updated = agent_line.sub("", link.sub(r"\1", text))
        if updated != text:
            document.write_text(updated)


def build(plugin: Path, out: Path) -> list[str]:
    names = ["full"] + [f"minus-{skill}" for skill in REFERENCES]
    for name in names:
        target = out / name
        if target.exists():
            shutil.rmtree(target)
        shutil.copytree(plugin, target)
        if name != "full":
            remove_skill(target, name.removeprefix("minus-"))
    return names


if __name__ == "__main__":
    for name in build(Path(sys.argv[1]).resolve(), Path(sys.argv[2]).resolve()):
        print(name)
