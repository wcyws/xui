#!/usr/bin/env python3
"""ZSB-A11 — Inventory Reference checkout readiness.

Read-only inventory of the seven Reference checkouts. For an existing checkout it
reports HEAD, detached/dirty state and exactness vs the manifest pin using
read-only Git commands only. For an absent checkout it emits a copyable clone
command but never clones. Nothing is reset, cleaned, checked out or deleted.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
import subprocess
import sys

import yaml

MANIFEST = "docs/catalog/reference_manifest.yaml"


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def ro(repo: str, args: list[str]):
    """Run a read-only git command, returning (stdout, ok)."""
    try:
        out = subprocess.run(["git", "-C", repo, *args], capture_output=True, text=True, timeout=20)
        return out.stdout.strip(), out.returncode == 0
    except Exception:  # noqa: BLE001
        return "", False


def inspect(repo_root: str, entry: dict) -> dict:
    repo = entry["repository"]
    local_path = entry["local_path"]
    phys = os.path.join(repo_root, local_path)
    row = {
        "id": entry["id"], "repository": repo, "local_path": local_path,
        "source_url": f"https://github.com/{repo}",
        "state": "absent", "head": None, "detached": None, "dirty": None,
        "exact_pin": None, "manifest_pinned_commit": entry.get("pinned_commit"),
        "manifest_latest_seen": entry.get("verification", {}).get("latest_seen_commit"),
        "clone_command": f"git clone --depth 1 https://github.com/{repo} {local_path}",
        "note": "Absent: clone command only; not cloned.",
    }
    if not os.path.isdir(phys):
        return row
    head, ok = ro(phys, ["rev-parse", "HEAD"])
    if not ok:
        row["state"] = "not-a-git-checkout"
        row["note"] = "Path exists but is not a usable git checkout."
        return row
    symref, _ = ro(phys, ["symbolic-ref", "-q", "HEAD"])
    porcelain, _ = ro(phys, ["status", "--porcelain"])
    detached = symref == ""
    dirty = bool(porcelain)
    pin = entry.get("pinned_commit")
    exact = (pin is not None and head == pin)
    row.update({
        "state": "present", "head": head, "detached": detached,
        "dirty": dirty, "exact_pin": exact,
        "note": ("detached HEAD" if detached else f"on branch {symref}") +
                ("; dirty working tree" if dirty else "; clean"),
    })
    return row


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True, help="physical repo root containing reference_projects/")
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()

    man_blob = git(ns.repo, ["show", f"{ns.source_base}:{MANIFEST}"])
    manifest = yaml.safe_load(man_blob)
    rows = [inspect(ns.repo, e) for e in manifest.get("repositories", [])]
    present = [r for r in rows if r["state"] == "present"]
    absent = [r for r in rows if r["state"] == "absent"]

    summary = {
        "source_base": ns.source_base,
        "manifest_input_sha256": sha256(man_blob),
        "reference_count": len(rows),
        "present": len(present),
        "absent": len(absent),
        "exact_pin_matches": sum(1 for r in present if r["exact_pin"]),
        "dirty": sum(1 for r in present if r["dirty"]),
        "note": "Read-only inventory; absent checkouts emit a clone command and are not cloned.",
    }

    os.makedirs(ns.out, exist_ok=True)
    with open(os.path.join(ns.out, "checkout_readiness.json"), "w", encoding="utf-8") as fh:
        json.dump({"summary": summary, "rows": rows}, fh, ensure_ascii=False, indent=2, sort_keys=True)
        fh.write("\n")
    with open(os.path.join(ns.out, "checkout_readiness.json"), "rb") as fh:
        cr_hash = sha256(fh.read())
    with open(os.path.join(ns.out, "clone_commands.sh"), "w", encoding="utf-8") as fh:
        fh.write("#!/usr/bin/env bash\n# Copyable clone commands for ABSENT Reference checkouts only.\n")
        fh.write("# Generated read-only by ZSB-A11; review before running.\n")
        for r in absent:
            fh.write(f"{r['clone_command']}\n")

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-A11 receipt — Inventory Reference checkout readiness

- **Issue:** <https://github.com/wcyws/xui/issues/284> · **Task:** `ZSB-A11` · **Batch:** #272
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Method
Read-only Git commands on existing checkouts under `{ns.repo}/reference_projects/`;
absent checkouts emit a clone command and are never cloned. No reset/clean/checkout/delete.

## Rows ({len(present)} present, {len(absent)} absent)
| id | repository | state | head | detached | dirty | exact_pin |
|---|---|---|---|---|---|---|
""")
        for r in rows:
            fh.write(f"| {r['id']} | {r['repository']} | {r['state']} | `{(r['head'] or '')[:12]}` | {r['detached']} | {r['dirty']} | {r['exact_pin']} |\n")
        fh.write(f"""
## Artifacts
| file | sha-256 |
|---|---|
| checkout_readiness.json | `{cr_hash}` |

## Minimum proof
- One state row per Reference; existing checkouts inspected read-only; absent yields a command, not cloned.
- No reset/clean/delete. Deterministic given unchanged checkouts.

```
ZCODE_STATUS state=codex-review issue=284 branch=zcode/ZSB-A11-ref-checkout-readiness pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({"present": len(present), "absent": len(absent),
                      "exact_pin": summary["exact_pin_matches"], "dirty": summary["dirty"]}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
