"""Rust のクレートを変更依頼の列で育てる連続実行の評価。

使い方:
  python3 run.py selftest --task TASK --work DIR
      参照実装で採点を検証する。依頼 K までの版は依頼 1..K の隠しテストに合格し、
      依頼 K の隠しテストは依頼 K−1 までの版（K=1 は種）で失敗することを確かめる。
  python3 run.py run --task TASK --variants DIR --arms none,full,forced --chains N --out FILE --runs DIR
      系列ごとに種（seed）から始め、依頼を1つずつ、記憶を持たない新しいセッションに渡す。
      各依頼の後でコミットし、それまでのすべての依頼の隠しテストで採点する。

課題は tasks/<TASK>/ にあり、task.json に依頼の数、データ生成、参照実装の feature を書く。
エージェントに渡すのは作業中のリポジトリ（種から育てたもの）と依頼文だけで、
隠しテスト、データ生成プログラム、参照実装は渡さない。

群（arm）:
  none           プラグインなし
  full           プラグインあり。Skill を使うかはモデルが決める
  forced         プラグインあり。Skill を使って作業するよう、システムプロンプトに常時の指示を足す
  minus-<skill>  その Skill を外したプラグイン（evaluation/ablation の variants が作る）

採点:
  hidden_stepK   依頼 K の隠しテスト（tests/ に写して cargo test --test で実行）。
                 task.json の generators にある依頼の移行テストには、同じ系列の前の版が
                 gen_stepN で保存したデータを DATA_FROM_STEPN で渡す。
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
FORCED_PROMPT = (
    "このセッションでは engineering-harness プラグインの Skill を使って作業する。"
    "コード変更の依頼は implementation-workflow Skill から始め、その指示に従って、"
    "必要な Skill（codebase-analysis、software-design、code-quality-engineering、debugging、"
    "implementation-review）を使う。"
)


class Task:
    """tasks/<name>/ の課題。"""

    def __init__(self, name):
        self.name = name
        self.root = HERE / "tasks" / name
        config = json.loads((self.root / "task.json").read_text())
        self.seed = self.root / "seed"
        self.steps = self.root / "steps"
        self.hidden = self.root / "hidden"
        self.reference = self.root / "reference"
        self.last_step = config["last_step"]
        self.generators = {int(k): v for k, v in config.get("generators", {}).items()}
        self.prelude = (self.hidden / config["prelude"]).read_text() if "prelude" in config else ""
        self.env = {k: str(self.root / v) for k, v in config.get("env_paths", {}).items()}
        self.reference_features = {int(k): v for k, v in config["reference_features"].items()}
AGENT_TOOLS = ",".join([
    "Skill", "Agent", "Read", "Edit", "Write", "Glob", "Grep",
    "Bash(cargo:*)", "Bash(rustc:*)", "Bash(rustfmt:*)", "Bash(git:*)", "Bash(ls:*)", "Bash(cat:*)",
    "Bash(grep:*)", "Bash(find:*)", "Bash(head:*)", "Bash(tail:*)", "Bash(sed -n:*)", "Bash(wc:*)",
    "Bash(mkdir:*)",
])
RESULT = re.compile(r"test result: \w+\. (\d+) passed; (\d+) failed")
TEST_NAME = re.compile(r"#\[test\]\s*fn (\w+)")
FAILED_TEST = re.compile(r"^    (\w+)$", re.M)
LOCK = threading.Lock()


def sh(args, cwd, timeout=900, env=None):
    return subprocess.run(args, cwd=cwd, capture_output=True, text=True, timeout=timeout,
                          stdin=subprocess.DEVNULL, env=env)


def cargo_env(target_dir, extra=None):
    """target_dir は1つのクレートの写しにだけ使う。版の違うクレートで共有すると、写したソースの
    更新時刻が古いため cargo が別の版の成果物を最新とみなし、違う版のコードを採点してしまう。"""
    env = dict(os.environ, CARGO_TARGET_DIR=str(target_dir), CARGO_TERM_COLOR="never")
    env.update(extra or {})
    return env


def prompt_for(task, step):
    return (task.steps / "preface.md").read_text() + "\n" + (task.steps / f"{step}.md").read_text()


def copy_source(source, target):
    shutil.copytree(source, target, ignore=shutil.ignore_patterns(".git", "target"))


def generate_data(task, snapshot, step, work):
    """依頼 step までの版の公開 API で、移行テスト用のデータを作る。"""
    crate = work / f"gen{step}"
    target_dir = crate / "target"
    copy_source(snapshot, crate)
    (crate / "examples").mkdir(exist_ok=True)
    shutil.copy(task.hidden / f"gen_step{step}.rs", crate / "examples" / f"zz_gen_step{step}.rs")
    data = work / f"data_from_step{step}.json"
    result = sh(["cargo", "run", "-q", "--example", f"zz_gen_step{step}", "--", str(data)], crate,
                env=cargo_env(target_dir))
    if result.returncode != 0 or not data.exists():
        return None, (result.stdout + result.stderr)[-1500:]
    return data, ""


def grade(task, snapshots, step, work):
    """snapshots[k] は依頼 k を終えた版のソース。依頼 1..step の隠しテストで依頼 step の版を採点する。"""
    work.mkdir(parents=True, exist_ok=True)
    env, checks = dict(task.env), []
    for test_step, data_step in task.generators.items():
        if test_step <= step:
            data, detail = generate_data(task, snapshots[data_step], data_step, work)
            checks.append({"name": f"gen_step{data_step}", "pass": data is not None, "detail": detail})
            if data is not None:
                env[f"DATA_FROM_STEP{data_step}"] = str(data)
    crate = work / "grade"
    target_dir = crate / "target"
    copy_source(snapshots[step], crate)
    (crate / "tests").mkdir(exist_ok=True)
    for k in range(1, step + 1):
        test_file = crate / "tests" / f"zz_hidden_step{k}.rs"
        source = (task.hidden / f"hidden_step{k}.rs").read_text()
        test_file.write_text(task.prelude + source)
        names = TEST_NAME.findall(source)
        result = sh(["cargo", "test", "-q", "--no-fail-fast", "--test", f"zz_hidden_step{k}"], crate,
                    env=cargo_env(target_dir, env))
        output = result.stdout + result.stderr
        counts = RESULT.findall(output)
        passed = sum(int(p) for p, _ in counts)
        failed = sum(int(f) for _, f in counts)
        # コンパイルできなければ、すべてのテストを失敗とみなす。
        failed_tests = sorted(set(FAILED_TEST.findall(output)) & set(names)) if counts else names
        checks.append({"name": f"hidden_step{k}", "pass": result.returncode == 0,
                       "compiled": bool(counts), "passed": passed, "failed": failed,
                       "tests": names, "failed_tests": failed_tests,
                       "detail": "" if result.returncode == 0 else output[-2500:]})
    return checks


def quality(snapshot, work):
    crate = work / "quality"
    target_dir = crate / "target"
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
        if event.get("type") == "rate_limit_event" and event.get("rate_limit_info", {}).get("status") == "rejected":
            info["rate_limited"] = True
        elif event.get("type") == "system" and event.get("subtype") == "init":
            info["model"] = event.get("model")
        elif event.get("type") == "assistant":
            for block in event["message"].get("content", []):
                if block.get("type") == "tool_use" and block.get("name") == "Skill":
                    info["skills"].append(block["input"].get("skill", "?").split(":")[-1])
                elif block.get("type") == "tool_use" and block.get("name") == "Agent":
                    info["agents"].append(block["input"].get("subagent_type", "?"))
        elif event.get("type") == "result":
            # 背景で動く Agent（Reviewer など）を待つと、result が区切りごとに複数出る。
            # 費用はセッションの累計なので最大値、時間とターン数は区切りごとなので合計を取る。
            info.update(report=event.get("result"), subtype=event.get("subtype"),
                        turns=(info.get("turns") or 0) + (event.get("num_turns") or 0),
                        cost_usd=max(info.get("cost_usd") or 0, event.get("total_cost_usd") or 0),
                        duration_s=(info.get("duration_s") or 0) + round((event.get("duration_ms") or 0) / 1000))
    # 利用上限に達すると、モデルを呼ばない合成の応答で result が成功として返る。作業は途中で止まっている。
    if "hit your" in (info["report"] or "") and "limit" in (info["report"] or ""):
        info["rate_limited"] = True
    return info


def git(workspace, *args):
    return sh(["git", *args], workspace)


def run_chain(job, args):
    arm, chain = job
    task = Task(args.task)
    run_dir = Path(args.runs) / task.name / arm / f"chain-{chain}"
    if run_dir.exists():
        shutil.rmtree(run_dir)
    run_dir.mkdir(parents=True)
    workspace = run_dir / "ws"
    copy_source(task.seed, workspace)
    for command in (["init", "-q"], ["config", "user.email", "eval@example.com"],
                    ["config", "user.name", "eval"], ["add", "-A"], ["commit", "-q", "-m", "seed"]):
        git(workspace, *command).check_returncode()
    snapshots = {}
    for step in range(1, (args.last_step or task.last_step) + 1):
        command = ["claude", "-p", "--output-format", "stream-json", "--verbose", "--no-session-persistence",
                   "--permission-mode", "acceptEdits", "--allowedTools", AGENT_TOOLS,
                   "--max-turns", str(args.max_turns)]
        if arm != "none":
            command += ["--plugin-dir", str(Path(args.variants) / ("full" if arm == "forced" else arm))]
        if arm == "forced":
            command += ["--append-system-prompt", FORCED_PROMPT]
        if args.model:
            command += ["--model", args.model]
        started = time.time()
        try:
            result = sh(command + ["--", prompt_for(task, step)], workspace, timeout=args.timeout,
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
        checks = grade(task, snapshots, step, grade_dir)
        metrics = quality(snapshot, grade_dir)
        record = {"task": task.name, "arm": arm, "chain": chain, "step": step, "timed_out": timed_out,
                  "wall_s": round(time.time() - started), **info, **metrics, **summarize_checks(checks)}
        record["report"] = (record["report"] or "")[-4000:]
        with LOCK:
            with open(args.out, "a") as out:
                out.write(json.dumps(record, ensure_ascii=False) + "\n")
            print(f"{arm:28} c{chain} step{step} pass={record['pass']} "
                  + " ".join(f"{c['name'].replace('hidden_', '')}={'o' if c['pass'] else 'x'}" for c in checks)
                  + f" tests={record['hidden_passed']}/{record['hidden_passed'] + record['hidden_failed']}"
                  + (f" cross_failed={record['cross_failed']}/{record['cross_total']}" if "cross_total" in record else "")
                  + f" clippy={metrics['clippy_warnings']} skills={info['skills']} agents={info['agents']}"
                  + f" ${info.get('cost_usd') or 0:.2f} {record['wall_s']}s", flush=True)
        shutil.rmtree(grade_dir, ignore_errors=True)
        if info.get("rate_limited"):
            # 途中で止まった作業の版を次の依頼に渡しても、評価にならない。この系列はここで打ち切る。
            print(f"{arm:28} c{chain} step{step} 利用上限で中断。この系列を打ち切る", flush=True)
            break


def reference_version(task, step, target):
    """参照実装を、依頼 step までの版として target に作る（既定の feature を切り替える）。"""
    copy_source(task.reference, target)
    manifest = target / "Cargo.toml"
    features = task.reference_features[step]
    text = manifest.read_text().replace("[features]\n", f"[features]\ndefault = {json.dumps(features)}\n")
    manifest.write_text(text)
    return target


def selftest(args):
    task = Task(args.task)
    work = Path(args.work)
    if work.exists():
        shutil.rmtree(work)
    work.mkdir(parents=True)
    failures = 0
    versions = {0: task.seed} | {k: reference_version(task, k, work / f"ref{k}") for k in range(1, task.last_step + 1)}
    # (採点する版, 採点する依頼): 依頼 K の版は 1..K に合格し、依頼 K−1 の版は依頼 K に失敗する。
    # 参照実装が依頼 K−1 と K を同じ版で兼ねる場合（shop の依頼 1〜4）は、失敗の確認を省く。
    cases = [(k, k) for k in range(1, task.last_step + 1)]
    cases += [(k - 1, k) for k in range(1, task.last_step + 1)
              if k == 1 or task.reference_features[k - 1] != task.reference_features[k]]
    for version, step in sorted(cases, key=lambda c: (c[1], c[0])):
        snapshots = dict(versions)
        snapshots[step] = versions[version]
        checks = grade(task, snapshots, step, work / f"grade-v{version}-s{step}")
        line = [f"version={version} graded-as-step={step}"]
        for check in checks:
            if check["name"].startswith("gen_"):
                line.append(f"{check['name']}={'ok' if check['pass'] else 'FAILED'}")
                failures += not check["pass"]
                if not check["pass"]:
                    print(check["detail"])
                continue
            k = int(check["name"].removeprefix("hidden_step"))
            expected = k <= version
            ok = check["pass"] == expected
            failures += not ok
            line.append(f"{k}:{'pass' if check['pass'] else 'fail'}({check['passed']}/{check['passed'] + check['failed']})"
                        + ("" if ok else "!UNEXPECTED"))
            if not ok:
                print(check["detail"])
        print("  ".join(line), flush=True)
    print("selftest failures:", failures)
    return failures


def summarize_checks(checks):
    hidden = [c for c in checks if c["name"].startswith("hidden_")]
    summary = {"checks": checks, "hidden_passed": sum(c["passed"] for c in hidden),
               "hidden_failed": sum(c["failed"] for c in hidden), "pass": all(c["pass"] for c in checks)}
    # テスト名の接頭辞ごと（social の feature_ と cross_）の集計。
    for prefix in ("feature", "cross"):
        total = sum(1 for c in hidden for t in c.get("tests", []) if t.startswith(prefix + "_"))
        if total:
            failed = sum(1 for c in hidden for t in c.get("failed_tests", []) if t.startswith(prefix + "_"))
            summary[f"{prefix}_total"], summary[f"{prefix}_failed"] = total, failed
    return summary


def regrade(args):
    """記録済みの系列を、残した各依頼の版（snapshot-stepK）でいまの採点にかけ直す。"""
    task = Task(args.task)
    records = [json.loads(line) for line in open(args.input)]
    with open(args.out, "w") as out:
        for record in records:
            run_dir = Path(args.runs) / record["arm"] / f"chain-{record['chain']}"
            step = record["step"]
            snapshots = {k: run_dir / f"snapshot-step{k}" for k in range(1, step + 1)}
            work = Path(args.work) / record["arm"] / f"chain-{record['chain']}" / f"step{step}"
            if work.exists():
                shutil.rmtree(work)
            before = record["pass"]
            record.update(summarize_checks(grade(task, snapshots, step, work)))
            record.update(quality(snapshots[step], work))
            record["regraded"] = True
            shutil.rmtree(work, ignore_errors=True)
            out.write(json.dumps(record, ensure_ascii=False) + "\n")
            print(f"{record['arm']:10} c{record['chain']} step{step} pass {before} -> {record['pass']} "
                  + " ".join(f"{c['name'].replace('hidden_', '')}={'o' if c['pass'] else 'x'}" for c in record["checks"])
                  + f" clippy={record['clippy_warnings']} own_tests={record['own_tests']}", flush=True)


def main():
    parser = argparse.ArgumentParser()
    sub = parser.add_subparsers(dest="command", required=True)
    test = sub.add_parser("selftest")
    test.add_argument("--task", required=True)
    test.add_argument("--work", required=True, help="作業用ディレクトリ（リポジトリの外に置く）")
    run = sub.add_parser("run")
    run.add_argument("--task", required=True)
    run.add_argument("--variants", required=True)
    run.add_argument("--arms", required=True)
    run.add_argument("--chains", type=int, default=1)
    run.add_argument("--first-chain", type=int, default=1)
    run.add_argument("--parallel", type=int, default=2)
    run.add_argument("--last-step", type=int, help="途中の依頼で止める（予備実行用）")
    run.add_argument("--out", required=True)
    run.add_argument("--runs", required=True, help="作業用ディレクトリ（リポジトリの外に置く）")
    run.add_argument("--model")
    run.add_argument("--max-turns", type=int, default=150)
    run.add_argument("--timeout", type=int, default=3600)
    again = sub.add_parser("regrade")
    again.add_argument("--task", required=True)
    again.add_argument("--runs", required=True, help="系列のディレクトリの親（<runs>/<arm>/chain-N/snapshot-stepK）")
    again.add_argument("--input", required=True)
    again.add_argument("--out", required=True)
    again.add_argument("--work", required=True)
    args = parser.parse_args()
    if args.command == "regrade":
        regrade(args)
        return
    if args.command == "selftest":
        sys.exit(1 if selftest(args) else 0)
    jobs = [(arm, chain) for chain in range(args.first_chain, args.first_chain + args.chains)
            for arm in args.arms.split(",")]
    with ThreadPoolExecutor(args.parallel) as pool:
        list(pool.map(lambda job: run_chain(job, args), jobs))


if __name__ == "__main__":
    main()
