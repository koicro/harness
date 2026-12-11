"""参照実装に典型的な誤りを1つずつ入れ（変異体）、狙った依頼の隠しテストが失敗することを確かめる。

使い方: python3 mutants.py <作業用ディレクトリ（リポジトリの外に置く）>
"""
import shutil
import sys
from pathlib import Path

import run

W = Path(sys.argv[1])
EXPECTED_FAILURE = {"f64-billing": 2, "u64-overflow": 2, "fifo-break": 4,
                    "partial-cancel-first-wh": 5, "no-cancel-movement": 6}
survivors = 0
shutil.rmtree(W, ignore_errors=True); W.mkdir(parents=True)
MUT = {
 "f64-billing": [("(subtotal * u128::from(100 - percent) * 110 / 1_000_000) as u64",
                  "((subtotal as f64 / 100.0) * (100 - percent) as f64 / 100.0 * 1.1).floor() as u64")],
 "u64-overflow": [("(subtotal * u128::from(100 - percent) * 110 / 1_000_000) as u64",
                   "(subtotal as u64) * u64::from(100 - percent) * 110 / 1_000_000")],
 "fifo-break": [("                self.orders.insert(id, order);\n            }\n",
                 "                self.orders.insert(id, order);\n            } else { break; }\n")],
 "partial-cancel-first-wh": [("let last = parts.last_mut().unwrap();", "let last = parts.first_mut().unwrap();"),
                             ("                        parts.pop();", "                        parts.remove(0);")],
 "no-cancel-movement": [('s.record(sku, &warehouse, back as i64, "Cancel", Some(order_id));', "")],
}
for name, edits in MUT.items():
    base = {}
    for level in (4, 5, 6):
        d = run.reference_level(level, W / name / f"ref{level}")
        src = d / "src/lib.rs"; t = src.read_text()
        for old, new in edits:
            assert t.count(old) >= 1, (name, old); t = t.replace(old, new)
        src.write_text(t); base[level] = d
    snaps = {k: base[4] for k in range(1, 5)} | {5: base[5], 6: base[6]}
    checks = run.grade(snaps, 6, W / name / "grade", W / "target")
    killed = not next(c for c in checks if c["name"] == f"hidden_step{EXPECTED_FAILURE[name]}")["pass"]
    survivors += not killed
    print(f"{name:24}", "killed" if killed else "SURVIVED",
          " ".join(f"{c['name']}={'o' if c['pass'] else 'x'}" for c in checks), flush=True)
print("survivors:", survivors)
sys.exit(1 if survivors else 0)
