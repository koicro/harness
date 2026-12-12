"""Inspect the Skills Codex discovers in each arm without making model calls."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
from threading import Timer

import run
import variants

ROOT = Path(__file__).resolve().parents[2]
PLUGIN = "engineering-harness@engineering-harness-local"


def codex(args, cwd, env):
    result = subprocess.run(["codex", *args], cwd=cwd, env=env, timeout=30,
                            capture_output=True, text=True)
    if result.returncode:
        raise RuntimeError(result.stderr)
    return result.stdout


def list_skills(ws, env):
    # Keep stdin open until the server returns the response to skills/list.
    with subprocess.Popen(["codex", "app-server", "--listen", "stdio://"],
                          stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                          cwd=ws, env=env, stderr=subprocess.DEVNULL, text=True) as server:
        def request(i, method, params):
            print(json.dumps(dict(id=i, method=method, params=params)), file=server.stdin, flush=True)
            for line in server.stdout:
                message = json.loads(line)
                if message.get("id") == i:
                    if "error" in message:
                        raise RuntimeError(message["error"])
                    return message["result"]
            raise RuntimeError("Codex closed the connection")
        timeout = Timer(30, server.kill)
        timeout.start()
        try:
            request(1, "initialize", {"clientInfo": {"name": "pilot", "version": "1"}})
            result = request(2, "skills/list", {"cwds": [str(ws)], "forceReload": True})
            entry, = result["data"]
            if entry["errors"]:
                raise ValueError(entry["errors"])
            return [s for s in entry["skills"] if s["enabled"]]
        finally:
            timeout.cancel()
            server.kill()


def inspect_arm(root, arm):
    case = root / arm
    home = case / "home"
    home.mkdir(parents=True)
    env = dict(os.environ, CODEX_HOME=str(home))
    ws = case / "ws"
    run.prepare("snow-alert", ws)
    if arm != "none":
        market = case / "market"
        shutil.copytree(ROOT / ".agents/plugins", market / ".agents/plugins")
        shutil.copytree(root / "variants" / arm, market / "plugin")
        codex(["plugin", "marketplace", "add", str(market)], ws, env)
        codex(["plugin", "add", PLUGIN], ws, env)
    skills = list_skills(ws, env)
    own = [s for s in skills if s.get("pluginId") == PLUGIN]
    others = sorted(s["name"] for s in skills if s not in own)
    actual = sorted(s["name"].split(":")[-1] for s in own)
    expected = [] if arm == "none" else sorted(
        name for name in variants.REFERENCES if arm != "minus-" + name)
    if actual != expected:
        raise ValueError(f"{arm}: expected {expected}, got {actual}")
    for skill in own:
        name = skill["name"].split(":")[-1]
        path = Path(skill["path"])
        refs = path.parents[2] / "references"
        for file in (path, refs / "COMMON_RULES.md", refs / variants.REFERENCES[name]):
            if not file.is_file():
                raise FileNotFoundError(file)
    if arm.startswith("minus-"):
        removed = arm.removeprefix("minus-")
        plugin = Path(own[0]["path"]).parents[2]
        if (plugin / "references" / variants.REFERENCES[removed]).exists():
            raise ValueError(f"{arm}: excluded reference still installed")
    return others, actual


def main():
    print(subprocess.check_output(["codex", "--version"], text=True).strip())
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        arms = variants.build(ROOT / "plugin", root / "variants")
        baseline, _ = inspect_arm(root, "none")
        print(f"none: 0 harness Skills, {len(baseline)} other Skills")
        for arm in arms:
            others, actual = inspect_arm(root, arm)
            if others != baseline:
                raise ValueError(f"{arm}: other Skills changed")
            print(f"{arm}: {len(actual)} harness Skills, expected names and files OK")


if __name__ == "__main__":
    main()
