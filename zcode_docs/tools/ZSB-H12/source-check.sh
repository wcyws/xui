#!/usr/bin/env bash
# ZSB-H12 source-check: independently re-verify, against the git object
# store, EVERY resolved declared-input edge recorded in the committed
# accepted_lineage_refresh.json:
#   * the declared source base exists;
#   * the resolved repo path exists at that base;
#   * the blob hash there equals the declared hash (sha256 or blob sha1 by
#     the recorded hash kind) -- the exact resolution rule re-proven;
#   * the recorded input presence at the mailbox commit recomputes.
# Also re-verifies the cross-base fact (1472317 ancestor of 64499df, no
# production Go / web file in their diff) and prints a representative
# consumer table. Read-only; python3 stdlib only.
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "$TOOL_DIR/../../.." && pwd)"
MAILBOX="bb32a11bc4c29a29c67a3d7b8e388519db60f804"

python3 - "$REPO" "$MAILBOX" <<'PYEOF'
import hashlib, json, os, subprocess, sys

repo, mailbox = sys.argv[1], sys.argv[2]

def git(args):
    p = subprocess.run(["git", "-C", repo, *args], capture_output=True)
    return p.returncode == 0, p.stdout

with open(os.path.join(repo, "zcode_docs/artifacts/ZSB-H12/",
                       "accepted_lineage_refresh.json"), encoding="utf-8") as fh:
    doc = json.load(fh)

ok_blobs, ok_blobs256 = {}, {}

def blob_sha1(commit, path):
    key = (commit, path)
    if key not in ok_blobs:
        good, out = git(["rev-parse", "%s:%s" % (commit, path)])
        ok_blobs[key] = out.decode().strip() if good else None
    return ok_blobs[key]

def blob_sha256(commit, path):
    key = (commit, path)
    if key not in ok_blobs256:
        oid = blob_sha1(commit, path)
        if oid is None:
            ok_blobs256[key] = None
        else:
            good, out = git(["cat-file", "blob", oid])
            # an empty blob legitimately yields b"" (falsy) output
            ok_blobs256[key] = hashlib.sha256(out).hexdigest() if good else None
    return ok_blobs256[key]

# cross-base fact
good, out = git(["merge-base", "--is-ancestor",
                 "147231777d3e84e2519df8f27f4166bd506cc8be",
                 "64499dfa7abd49c73d9ecd6303c161071d4614cb"])
assert good, "cross-base ancestry failed"
good, out = git(["diff", "--name-only",
                 "147231777d3e84e2519df8f27f4166bd506cc8be",
                 "64499dfa7abd49c73d9ecd6303c161071d4614cb"])
prod = [p for p in out.decode().splitlines()
        if p.startswith("web/")
        or (p.endswith(".go") and not p.startswith("zcode_docs/"))]
assert not prod, "cross-base diff touches production files: %s" % prod
print("cross-base fact: 1472317 is an ancestor of 64499df; diff touches "
      "%d file(s), 0 production Go/web files"
      % len([p for p in out.decode().splitlines() if p.strip()]))

edges, failures = 0, 0
for rec in doc["records"]:
    for e in rec["lineage"]["declared_inputs"]:
        edges += 1
        base, rp = e["source_base"], e["resolved_repo_path"]
        if blob_sha1(base, rp) is None:
            failures += 1
            print("FAIL missing at base %s: %s" % (base, rp))
            continue
        if e["hash_kind"] == "blob_sha1":
            got = blob_sha1(base, rp)
        else:
            got = blob_sha256(base, rp)
        if got != e["declared_hash"]:
            failures += 1
            print("FAIL hash at base %s for %s: %s != %s"
                  % (base, rp, got, e["declared_hash"]))
            continue
        if e["input_present_at_mailbox_commit"] != (
            blob_sha1(mailbox, rp) is not None
        ) or e["input_mailbox_blob_sha1"] != blob_sha1(mailbox, rp):
            failures += 1
            print("FAIL mailbox presence for %s" % rp)

print("resolved edges re-verified at their declared frozen bases: "
      "%d/%d, failures: %d" % (edges - failures, edges, failures))

print("representative consumers (first 5 in sorted record order):")
shown = 0
for rec in doc["records"]:
    if shown >= 5:
        break
    for e in rec["lineage"]["declared_inputs"]:
        print("  %-55s <- %s (%s, %s)" % (
            e["resolved_repo_path"], e["consumer"],
            e["lineage_source"], e["resolution"]))
        shown += 1
        break

sys.exit(1 if failures else 0)
PYEOF
