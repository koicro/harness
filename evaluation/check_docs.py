"""Check local inline links, heading anchors and Skill coverage with Python 3."""
import json
import re
import subprocess
from pathlib import Path
from urllib.parse import unquote, urlsplit

ROOT = Path(__file__).resolve().parents[1]


def variant_references():
    """evaluation/ablation/variants.go の References（Skill と詳細設計の組）を読む。"""
    source = (ROOT / "evaluation/ablation/variants.go").read_text(encoding="utf-8")
    block = re.search(r"var References = \[\]SkillReference\{(.*?)\n\}", source, re.S)
    if not block:
        raise SystemExit("evaluation/ablation/variants.go: References not found")
    return dict(re.findall(r'\{"([^"]+)", "([^"]+)"\}', block[1]))


REFERENCES = variant_references()


def markdown(path):
    fence = None
    for number, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
        marker = re.match(r"^ {0,3}(`{3,}|~{3,})", line)
        if fence:
            if line.strip().startswith(fence) and not line.strip().strip(fence[0]):
                fence = None
        elif marker:
            fence = marker[1]
        else:
            yield number, line
    if fence:
        raise ValueError(f"{path}: unclosed code fence")


def anchors(path):
    seen = set()
    for _, line in markdown(path):
        if match := re.match(r"^#{1,6}\s+(.+)", line):
            base = re.sub(r"[^\w -]", "", match[1].strip().lower()).replace(" ", "-")
            slug = base
            i = 0
            while slug in seen:
                i += 1
                slug = f"{base}-{i}"
            seen.add(slug)
    return seen


def main():
    names = subprocess.check_output(
        ["git", "ls-files", "-co", "--exclude-standard", "-z", "--", "*.md"],
        cwd=ROOT, text=True
    ).split("\0")
    files = [ROOT / name for name in names if name and (ROOT / name).is_file()]
    errors = []
    links = 0
    for path in files:
        for number, line in markdown(path):
            for href in re.findall(r"\]\(([^)]+)\)", line):
                url = urlsplit(href)
                if url.scheme or url.netloc:
                    continue
                links += 1
                target = path.parent / unquote(url.path) if url.path else path
                if not target.exists() or (
                    url.fragment and target.suffix == ".md"
                    and unquote(url.fragment) not in anchors(target)
                ):
                    errors.append(f"{path.relative_to(ROOT)}:{number}: {href}")

    skills = {p.parent.name for p in (ROOT / "plugin/skills").glob("*/SKILL.md")}
    routing = (ROOT / "evaluation/skill_routing/routing_cases.tsv").read_text()
    tasks = (ROOT / "evaluation/ablation/tasks").glob("*/task.json")
    coverage = {
        "routing": {line.split("\t")[1] for line in routing.splitlines()},
        "tasks": {json.loads(p.read_text())["skill"] for p in tasks},
        "variants": set(REFERENCES),
    }
    for label, names in coverage.items():
        if names != skills:
            errors.append(f"{label}: missing={skills - names}, unknown={names - skills}")
    for name, filename in REFERENCES.items():
        if not (ROOT / "plugin/references" / filename).is_file():
            errors.append(f"{name}: missing {filename}")
    if errors:
        raise SystemExit("\n".join(errors))
    print(f"{len(files)} Markdown files, {links} local links, {len(skills)} Skills OK")


if __name__ == "__main__":
    main()
