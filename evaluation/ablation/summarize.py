"""run.py の結果（JSONL）を、課題と版ごとの合格数の表にする。

使い方: python3 summarize.py results.jsonl [...]
"""
import json
import sys
from collections import Counter, defaultdict


def main(paths):
    records = [json.loads(line) for path in paths for line in open(path) if line.strip()]
    arms = list(dict.fromkeys(record["arm"] for record in records))
    tasks = list(dict.fromkeys(record["task"] for record in sorted(records, key=lambda r: r["task"])))
    cells = defaultdict(list)
    for record in records:
        cells[record["task"], record["arm"]].append(record)

    print("## 課題ごとの合格数（すべての採点項目に合格した回数 / 試行回数）\n")
    print("| 課題 | 主に測る Skill | " + " | ".join(arms) + " |")
    print("|---|---|" + "---|" * len(arms))
    for task in tasks:
        skill = next(r["skill"] for r in records if r["task"] == task)
        row = []
        for arm in arms:
            runs = cells[task, arm]
            row.append(f"{sum(r['pass'] for r in runs)}/{len(runs)}" if runs else "-")
        print(f"| {task} | {skill} | " + " | ".join(row) + " |")
    totals = []
    for arm in arms:
        runs = [r for r in records if r["arm"] == arm]
        totals.append(f"{sum(r['pass'] for r in runs)}/{len(runs)}")
    print("| 合計 | | " + " | ".join(totals) + " |")

    print("\n## 採点項目ごとの合格数\n")
    print("| 課題 | 項目 | " + " | ".join(arms) + " |")
    print("|---|---|" + "---|" * len(arms))
    for task in tasks:
        names = list(dict.fromkeys(c["name"] for r in records if r["task"] == task for c in r["checks"]))
        for name in names:
            row = []
            for arm in arms:
                results = [c["pass"] for r in cells[task, arm] for c in r["checks"] if c["name"] == name]
                row.append(f"{sum(results)}/{len(results)}" if results else "-")
            print(f"| {task} | {name} | " + " | ".join(row) + " |")

    print("\n## 起動した Skill（各試行で最初に起動したもの）と実行の規模\n")
    print("| 版 | 最初に起動した Skill | 平均ターン数 | 平均所要秒 | 合計費用（USD） | 時間切れ |")
    print("|---|---|---|---|---|---|")
    for arm in arms:
        runs = [r for r in records if r["arm"] == arm]
        first = Counter(r["skills"][0] if r["skills"] else "(none)" for r in runs)
        turns = [r.get("turns") or 0 for r in runs]
        seconds = [r.get("wall_s") or 0 for r in runs]
        cost = sum(r.get("cost_usd") or 0 for r in runs)
        timeouts = sum(bool(r.get("timed_out")) for r in runs)
        print(f"| {arm} | " + ", ".join(f"{k} {v}" for k, v in first.most_common())
              + f" | {sum(turns) / len(turns):.1f} | {sum(seconds) / len(seconds):.0f} | {cost:.2f} | {timeouts} |")


if __name__ == "__main__":
    main(sys.argv[1:])
