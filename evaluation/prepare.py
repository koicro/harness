"""Prepare two isolated workspaces for the cache-expiry comparison."""

from pathlib import Path
from subprocess import check_output
from tempfile import mkdtemp


HARNESS = Path(__file__).resolve().parents[1]
REVISION = "0faece4"
SOURCE = """def lookup(entries, key, now):
    if key not in entries:
        return None
    value, expires_at = entries[key]
    return value
"""
REQUEST = """lookup が期限切れの値を返す問題を修正してください。
expires_at は now と同じ単位の整数で、期限に達した時点で失効します。
None は無期限です。失効または未登録なら None を返してください。
登録済みの有効な値はそのまま返し、読み取りで entries を変更しないでください。
"""


def prepare():
    root = Path(mkdtemp(prefix="harness-comparison-"))
    for condition in ("control", "harness"):
        workspace = root / condition
        workspace.mkdir()
        (workspace / "cache.py").write_text(SOURCE, encoding="utf-8")
        (workspace / "TASK.md").write_text(REQUEST, encoding="utf-8")

    paths = check_output(
        ["git", "ls-tree", "-r", "--name-only", REVISION],
        cwd=HARNESS, text=True,
    ).splitlines()
    for path in paths:
        if not (path.startswith(".agents/skills/") or
                (path.endswith(".md") and path != "HARNESS_EVALUATION.md" and "/" not in path)):
            continue
        target = root / "harness" / path
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(check_output(["git", "show", f"{REVISION}:{path}"], cwd=HARNESS))
    return root


if __name__ == "__main__":
    print(prepare())
