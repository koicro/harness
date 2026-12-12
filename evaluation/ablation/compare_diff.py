"""Compare the patches supplied for spec reconstruction on fixed reference changes."""
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

import run

EXTRACT = run.HERE.parents[1] / "plugin/skills/spec-reconstruction/scripts/extract_diff.py"
CASES = {
    "billing-total": "shop/orders.py",
    "paging-bug": "paging.py",
    "search-limit": "catalog/store.py",
}


def compare(task, split=False):
    with tempfile.TemporaryDirectory() as tmp:
        ws = Path(tmp) / "ws"
        run.prepare(task, ws)
        shutil.copytree(run.TASKS / task / "reference", ws, dirs_exist_ok=True)
        source = CASES[task]
        extra = []
        if split:
            # Preserve the public import and move the new function to an untracked module.
            orders = ws / source
            base = (run.TASKS / task / "workspace" / source).read_text()
            function = orders.read_text().split("def billing_total", 1)[1]
            (ws / "shop/billing.py").write_text(
                "from decimal import Decimal, ROUND_DOWN\n\n\ndef billing_total" + function)
            orders.write_text(base + "\n\nfrom .billing import billing_total\n")
            extra.append("shop/billing.py")

        for check in run.load(task)["checks"]:
            result = run.CHECKS[check["type"]](task, check, ws, "")[0]
            if not result["pass"]:
                raise ValueError(result)

        def read(*args):
            return subprocess.run(args, cwd=ws, capture_output=True, check=True).stdout

        tracked = read("git", "diff", "--name-only", "HEAD").decode().splitlines()
        files = tracked + extra
        paths = [arg for path in files for arg in ("--path", path)]
        outputs = {
            "all": read("git", "diff", "HEAD"),
            "source": read("git", "diff", "HEAD", "--", source, *extra),
            "extract": read(sys.executable, EXTRACT, "HEAD", *paths),
        }
        # Use the Git index as an independent expected patch, after taking all samples.
        read("git", "add", "--", source, *extra)
        expected = [read("git", "diff", "--cached", "HEAD", "--", p) for p in [source, *extra]]
        if not all(expected):
            raise ValueError("empty expected patch")
        for method, patch in outputs.items():
            complete = all(part in patch for part in expected)
            tests = b"diff --git a/tests/" in patch
            print(task + ("-split" if split else ""), method, f"complete={complete}", f"tests={tests}")


if __name__ == "__main__":
    for case in CASES:
        compare(case)
    compare("billing-total", split=True)
