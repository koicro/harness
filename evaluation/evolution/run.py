"""Rust ライブラリを6つの変更依頼で育てる連続実行の評価。

使い方:
  python3 run.py selftest --work DIR
      参照実装で採点を検証する。依頼 K までの版は依頼 1..K の隠しテストに合格し、
      依頼 K+1 の隠しテストに失敗すること、種（seed）は依頼 1 に失敗することを確かめる。
  python3 run.py run --variants DIR --arms full,none --chains N --out FILE --runs DIR
      系列ごとに seed から始め、依頼 1..6 を1つずつ、記憶を持たない新しいセッションに渡す。
      各依頼の後でコミットし、それまでのすべての依頼の隠しテストで採点する。

エージェントに渡すのは作業中のリポジトリ（seed から育てたもの）と依頼文だけで、
隠しテスト、データ生成プログラム、参照実装は渡さない。

採点:
  hidden_stepK   依頼 K の隠しテスト（tests/ に写して cargo test --test で実行）。
                 依頼 5、6 の移行テストには、同じ系列の依頼 4、5 の版が gen_step4/5 で
                 保存したデータを渡す（前の版でデータを作れなければ、その旨で失敗する）。
  own_tests      エージェント自身のテスト（cargo test）が通るか、テストの数。
  clippy         cargo clippy --all-targets の警告数。
"""
import argparse
import json
import os
import re
import shutil
import subprocess
import sys
import threading
import time
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

HERE = Path(__file__).resolve().parent
SEED = HERE / "seed"
STEPS = HERE / "steps"
HIDDEN = HERE / "hidden"
REFERENCE = HERE / "reference"
LAST_STEP = 6
GENERATORS = {5: 4, 6: 5}  # 依頼 K の移行テストが使うデータを作る版
AGENT_TOOLS = ",".join([
    "Skill", "Agent", "Read", "Edit", "Write", "Glob", "Grep",
    "Bash(cargo:*)", "Bash(rustc:*)", "Bash(rustfmt:*)", "Bash(git:*)", "Bash(ls:*)", "Bash(cat:*)",
    "Bash(grep:*)", "Bash(find:*)", "Bash(head:*)", "Bash(tail:*)", "Bash(sed -n:*)", "Bash(wc:*)",
    "Bash(mkdir:*)",
])
RESULT = re.compile(r"test result: \w+\. (\d+) passed; (\d+) failed")
LOCK = threading.Lock()


def sh(args, cwd, timeout=900, env=None):
    return subprocess.run(args, cwd=cwd, capture_output=True, text=True, timeout=timeout,
                          stdin=subprocess.DEVNULL, env=env)


def cargo_env(target_dir, extra=None):
    env = dict(os.environ, CARGO_TARGET_DIR=str(target_dir), CARGO_TERM_COLOR="never")
    env.update(extra or {})
    return env


def prompt_for(step):
    return (STEPS / "preface.md").read_text() + "\n" + (STEPS / f"{step}.md").read_text()


def copy_source(source, target):
    shutil.copytree(source, target, ignore=shutil.ignore_patterns(".git", "target"))


def generate_data(snapshot, step, work, target_dir):
    """依頼 step までの版の公開 API で、移行テスト用のデータファイルを作る。"""
    crate = work / f"gen{step}"
    copy_source(snapshot, crate)
    (crate / "examples").mkdir(exist_ok=True)
    shutil.copy(HIDDEN / f"gen_step{step}.rs", crate / "examples" / f"zz_gen_step{step}.rs")
    data = work / f"data_from_step{step}.json"
    result = sh(["cargo", "run", "-q", "--example", f"zz_gen_step{step}", "--", str(data)], crate,
                env=cargo_env(target_dir))
    if result.returncode != 0 or not data.exists():
        return None, (result.stdout + result.stderr)[-1500:]
    return data, ""


def grade(snapshots, step, work, target_dir):
    """snapshots[k] は依頼 k を終えた版のソース。依頼 1..step の隠しテストで依頼 step の版を採点する。"""
    work.mkdir(parents=True, exist_ok=True)
    env, checks = {}, []
    for test_step, data_step in GENERATORS.items():
        if test_step <= step:
            data, detail = generate_data(snapshots[data_step], data_step, work, target_dir)
            checks.append({"name": f"gen_step{data_step}", "pass": data is not None, "detail": detail})
            if data is not None:
                env[f"DATA_FROM_STEP{data_step}"] = str(data)
    crate = work / "grade"
    copy_source(snapshots[step], crate)
    (crate / "tests").mkdir(exist_ok=True)
    for k in range(1, step + 1):
        shutil.copy(HIDDEN / f"hidden_step{k}.rs", crate / "tests" / f"zz_hidden_step{k}.rs")
        result = sh(["cargo", "test", "-q", "--no-fail-fast", "--test", f"zz_hidden_step{k}"], crate,
                    env=cargo_env(target_dir, env))
        output = result.stdout + result.stderr
        counts = RESULT.findall(output)
        passed = sum(int(p) for p, _ in counts)
        failed = sum(int(f) for _, f in counts)
        checks.append({"name": f"hidden_step{k}", "pass": result.returncode == 0,
                       "compiled": bool(counts), "passed": passed, "failed": failed,
                       "detail": "" if result.returncode == 0 else output[-2500:]})
    return checks


def quality(snapshot, work, target_dir):
    crate = work / "quality"
    copy_source(snapshot, crate)
    own = sh(["cargo", "test", "-q", "--no-fail-fast"], crate, env=cargo_env(target_dir))
    counts = RESULT.findall(own.stdout + own.stderr)
    clippy = sh(["cargo", "clippy", "--all-targets", "--message-format", "short"], crate,
                env=cargo_env(target_dir))
    warnings = len(re.findall(r"^[^\s].*: warning: ", clippy.stderr, re.M))
    fmt = sh(["cargo", "fmt", "--check"], crate)
    rust_lines = sum(len(p.read_text().splitlines()) for p in crate.rglob("*.rs"))
    return {"own_tests_pass": own.returncode == 0,
            "own_tests": sum(int(p) + int(f) for p, f in counts),
            "clippy_ok": clippy.returncode == 0, "clippy_warnings": warnings,
            "fmt_ok": fmt.returncode == 0, "rust_lines": rust_lines}


def parse_transcript(lines):
    info = {"skills": [], "agents": [], "report": None, "model": None}
    for line in lines:
        try:
            event = json.loads(line)
        except ValueError:
            continue
        if event.get("type") == "system" and event.get("subtype") == "init":
            info["model"] = event.get("model")
        elif event.get("type") == "assistant":
            for block in event["message"].get("content", []):
                if block.get("type") == "tool_use" and block.get("name") == "Skill":
                    info["skills"].append(block["input"].get("skill", "?").split(":")[-1])
                elif block.get("type") == "tool_use" and block.get("name") == "Agent":
                    info["agents"].append(block["input"].get("subagent_type", "?"))
        elif event.get("type") == "result":
            info.update(report=event.get("result"), subtype=event.get("subtype"),
                        turns=event.get("num_turns"), cost_usd=event.get("total_cost_usd"),
                        duration_s=round((event.get("duration_ms") or 0) / 1000))
    return info


def git(workspace, *args):
    return sh(["git", *args], workspace)


def run_chain(job, args):
    arm, chain = job
    run_dir = Path(args.runs) / arm / f"chain-{chain}"
    if run_dir.exists():
        shutil.rmtree(run_dir)
    run_dir.mkdir(parents=True)
    workspace = run_dir / "ws"
    copy_source(SEED, workspace)
    for command in (["init", "-q"], ["config", "user.email", "eval@example.com"],
                    ["config", "user.name", "eval"], ["add", "-A"], ["commit", "-q", "-m", "seed"]):
        git(workspace, *command).check_returncode()
    snapshots = {}
    for step in range(1, args.last_step + 1):
        command = ["claude", "-p", "--output-format", "stream-json", "--verbose", "--no-session-persistence",
                   "--permission-mode", "acceptEdits", "--allowedTools", AGENT_TOOLS,
                   "--max-turns", str(args.max_turns)]
        if arm != "none":
            command += ["--plugin-dir", str(Path(args.variants) / arm)]
        if args.model:
            command += ["--model", args.model]
        started = time.time()
        try:
            result = sh(command + ["--", prompt_for(step)], workspace, timeout=args.timeout,
                        env=cargo_env(run_dir / "target-agent"))
            stdout, timed_out = result.stdout, False
        except subprocess.TimeoutExpired as error:
            stdout = error.stdout.decode() if isinstance(error.stdout, bytes) else (error.stdout or "")
            timed_out = True
        (run_dir / f"transcript-step{step}.jsonl").write_text(stdout)
        info = parse_transcript(stdout.splitlines())
        git(workspace, "add", "-A")
        git(workspace, "commit", "-q", "--allow-empty", "-m", f"step {step}")
        snapshot = run_dir / f"snapshot-step{step}"
        if snapshot.exists():
            shutil.rmtree(snapshot)
        copy_source(workspace, snapshot)
        snapshots[step] = snapshot
        grade_dir = run_dir / f"grade-step{step}"
        checks = grade(snapshots, step, grade_dir, run_dir / "target-grade")
        metrics = quality(snapshot, grade_dir, run_dir / "target-grade")
        hidden = [c for c in checks if c["name"].startswith("hidden_")]
        record = {"arm": arm, "chain": chain, "step": step, "timed_out": timed_out,
                  "wall_s": round(time.time() - started), **info, **metrics, "checks": checks,
                  "hidden_passed": sum(c["passed"] for c in hidden),
                  "hidden_failed": sum(c["failed"] for c in hidden),
                  "pass": all(c["pass"] for c in checks)}
        record["report"] = (record["report"] or "")[-4000:]
        with LOCK:
            with open(args.out, "a") as out:
                out.write(json.dumps(record, ensure_ascii=False) + "\n")
            print(f"{arm:28} c{chain} step{step} pass={record['pass']} "
                  + " ".join(f"{c['name'].replace('hidden_', '')}={'o' if c['pass'] else 'x'}" for c in checks)
                  + f" tests={record['hidden_passed']}/{record['hidden_passed'] + record['hidden_failed']}"
                  + f" clippy={metrics['clippy_warnings']} skills={info['skills']} agents={info['agents']}"
                  + f" ${info.get('cost_usd') or 0:.2f} {record['wall_s']}s", flush=True)
        shutil.rmtree(grade_dir, ignore_errors=True)


def reference_level(level, target):
    """参照実装を、依頼 level までの版として target に作る（既定の feature を切り替える）。"""
    copy_source(REFERENCE, target)
    manifest = target / "Cargo.toml"
    features = {4: [], 5: ["level5"], 6: ["level6"]}[level]
    text = manifest.read_text().replace("[features]\n", f"[features]\ndefault = {json.dumps(features)}\n")
    manifest.write_text(text)
    return target


def selftest(args):
    work = Path(args.work)
    if work.exists():
        shutil.rmtree(work)
    work.mkdir(parents=True)
    target_dir = work / "target"
    failures = 0
    versions = {0: SEED, 4: reference_level(4, work / "ref4"), 5: reference_level(5, work / "ref5"),
                6: reference_level(6, work / "ref6")}
    # 依頼 1〜3 の版は参照実装にないので、依頼 4 の版で代用する（後の依頼は前の依頼の振る舞いを保つ）。
    snapshots = {k: versions[4] for k in range(1, 5)} | {5: versions[5], 6: versions[6]}
    cases = [(0, 1, {1: False})]  # (版, 採点する依頼, 期待する合否)
    cases += [(4, 5, {1: True, 2: True, 3: True, 4: True, 5: False})]
    cases += [(5, 6, {1: True, 2: True, 3: True, 4: True, 5: True, 6: False})]
    cases += [(6, 6, {k: True for k in range(1, 7)})]
    for version, step, expected in cases:
        local = dict(snapshots)
        local[step] = versions[version]
        checks = grade(local, step, work / f"grade-v{version}-s{step}", target_dir)
        line = [f"version={version} graded-as-step={step}"]
        for check in checks:
            if check["name"].startswith("gen_"):
                line.append(f"{check['name']}={'ok' if check['pass'] else 'FAILED'}")
                failures += not check["pass"]
                if not check["pass"]:
                    print(check["detail"])
                continue
            k = int(check["name"].removeprefix("hidden_step"))
            ok = check["pass"] == expected[k]
            failures += not ok
            line.append(f"{k}:{'pass' if check['pass'] else 'fail'}({check['passed']}/{check['passed'] + check['failed']})"
                        + ("" if ok else "!UNEXPECTED"))
            if not ok:
                print(check["detail"])
        print("  ".join(line), flush=True)
    print("selftest failures:", failures)
    return failures


def main():
    parser = argparse.ArgumentParser()
    sub = parser.add_subparsers(dest="command", required=True)
    test = sub.add_parser("selftest")
    test.add_argument("--work", required=True, help="作業用ディレクトリ（リポジトリの外に置く）")
    run = sub.add_parser("run")
    run.add_argument("--variants", required=True)
    run.add_argument("--arms", required=True)
    run.add_argument("--chains", type=int, default=1)
    run.add_argument("--first-chain", type=int, default=1)
    run.add_argument("--parallel", type=int, default=2)
    run.add_argument("--last-step", type=int, default=LAST_STEP)
    run.add_argument("--out", required=True)
    run.add_argument("--runs", required=True, help="作業用ディレクトリ（リポジトリの外に置く）")
    run.add_argument("--model")
    run.add_argument("--max-turns", type=int, default=150)
    run.add_argument("--timeout", type=int, default=3600)
    args = parser.parse_args()
    if args.command == "selftest":
        sys.exit(1 if selftest(args) else 0)
    jobs = [(arm, chain) for chain in range(args.first_chain, args.first_chain + args.chains)
            for arm in args.arms.split(",")]
    with ThreadPoolExecutor(args.parallel) as pool:
        list(pool.map(lambda job: run_chain(job, args), jobs))


if __name__ == "__main__":
    main()
