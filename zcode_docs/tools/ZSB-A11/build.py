#!/usr/bin/env python3
"""ZSB-A11 — Inventory Reference checkout readiness.

Read-only inventory of the seven Reference checkouts. For an existing checkout it
reports HEAD, detached/dirty state and exactness vs the manifest pin using
read-only Git commands only. For an absent checkout it emits a single copyable
command that clones AND detaches HEAD at the exact recorded commit
(``pinned_commit`` preferred, else ``verification.latest_seen_commit``) so the
working tree reproduces the inventoried snapshot; the clone is never executed by
this tool. Nothing is reset, cleaned, checked out or deleted.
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


def choose_commit(entry: dict) -> tuple[str | None, str]:
    """Pick the exact commit that reproduces the inventoried snapshot.

    The authoritative pin (``pinned_commit``) wins; otherwise the recorded
    ``latest_seen_commit`` is used. ``none`` means no exact commit is recorded
    and only a default-branch clone can be emitted.
    """
    pinned = entry.get("pinned_commit")
    latest = entry.get("verification", {}).get("latest_seen_commit")
    if pinned:
        return pinned, "pinned_commit"
    if latest:
        return latest, "latest_seen_commit"
    return None, "none"


def reproduction_command(url: str, local_path: str, chosen_commit: str | None) -> str:
    """Single safe, copyable command that clones AND detaches HEAD at the commit.

    ``--no-checkout`` avoids checking out the moving default-branch tip first;
    the follow-up ``git -C ... checkout`` detaches HEAD at the exact recorded
    commit so the working tree reproduces the inventoried snapshot. With no
    recorded commit there is nothing exact to pin, so a plain clone is emitted.
    """
    if chosen_commit:
        return (
            f"git clone --no-checkout {url} {local_path} "
            f"&& git -C {local_path} checkout -q {chosen_commit}"
        )
    return f"git clone {url} {local_path}  # no pinned/latest_seen commit recorded"


def inspect(repo_root: str, entry: dict) -> dict:
    repo = entry["repository"]
    local_path = entry["local_path"]
    phys = os.path.join(repo_root, local_path)
    url = f"https://github.com/{repo}"
    pinned = entry.get("pinned_commit")
    latest = entry.get("verification", {}).get("latest_seen_commit")
    chosen_commit, chosen_source = choose_commit(entry)
    row = {
        "id": entry["id"], "repository": repo, "local_path": local_path,
        "source_url": url,
        "state": "absent", "head": None, "detached": None, "dirty": None,
        "exact_pin": None,
        "manifest_pinned_commit": pinned, "manifest_latest_seen": latest,
        "chosen_commit": chosen_commit, "chosen_commit_source": chosen_source,
        "clone_command": reproduction_command(url, local_path, chosen_commit),
        "note": (
            f"Absent: copyable command clones and detaches HEAD at the "
            f"{chosen_source} commit; not cloned by this tool."
            if chosen_commit
            else "Absent: no exact commit recorded; default-branch clone only; not cloned."
        ),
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
        "reproduction_commit_sources": {
            "pinned_commit": sum(1 for r in rows if r["chosen_commit_source"] == "pinned_commit"),
            "latest_seen_commit": sum(1 for r in rows if r["chosen_commit_source"] == "latest_seen_commit"),
            "none": sum(1 for r in rows if r["chosen_commit_source"] == "none"),
        },
        "note": (
            "Read-only inventory; absent checkouts emit a copyable command that "
            "clones and detaches HEAD at the exact recorded commit and are not cloned."
        ),
    }

    os.makedirs(ns.out, exist_ok=True)
    with open(os.path.join(ns.out, "checkout_readiness.json"), "w", encoding="utf-8") as fh:
        json.dump({"summary": summary, "rows": rows}, fh, ensure_ascii=False, indent=2, sort_keys=True)
        fh.write("\n")
    with open(os.path.join(ns.out, "checkout_readiness.json"), "rb") as fh:
        cr_hash = sha256(fh.read())
    with open(os.path.join(ns.out, "clone_commands.sh"), "w", encoding="utf-8") as fh:
        fh.write("#!/usr/bin/env bash\n")
        fh.write("# Copyable reproduction commands for ABSENT Reference checkouts only.\n")
        fh.write("# Each line clones and detaches HEAD at the exact recorded commit\n")
        fh.write("# (pinned_commit preferred, else verification.latest_seen_commit).\n")
        fh.write("# Generated read-only by ZSB-A11; not executed by this tool; review before running.\n")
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
absent checkouts emit a copyable command that clones and detaches HEAD at the exact
recorded commit (`pinned_commit` preferred, else `verification.latest_seen_commit`) and
are never cloned by this tool. No reset/clean/checkout/delete.

## Rows ({len(present)} present, {len(absent)} absent)
| id | repository | state | head | detached | dirty | exact_pin | chosen_commit | via |
|---|---|---|---|---|---|---|---|---|
""")
        for r in rows:
            fh.write(
                f"| {r['id']} | {r['repository']} | {r['state']} | `{(r['head'] or '')[:12]}` "
                f"| {r['detached']} | {r['dirty']} | {r['exact_pin']} "
                f"| `{(r['chosen_commit'] or '')[:12]}` | {r['chosen_commit_source']} |\n"
            )
        fh.write(f"""
## Reproduction command source
`pinned_commit`: {summary['reproduction_commit_sources']['pinned_commit']} ·
`latest_seen_commit`: {summary['reproduction_commit_sources']['latest_seen_commit']} ·
`none`: {summary['reproduction_commit_sources']['none']}.

## Artifacts
| file | sha-256 |
|---|---|
| checkout_readiness.json | `{cr_hash}` |

## Minimum proof
- One state row per Reference; existing checkouts inspected read-only.
- Absent checkouts emit a command that clones and detaches HEAD at the exact recorded commit
  (source recorded per row); never cloned by this tool.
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
