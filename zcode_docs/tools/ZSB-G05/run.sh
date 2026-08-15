#!/usr/bin/env bash
# ZSB-G05 reproducible entrypoint: attach the accepted ZSB-E06..E10 runtime
# facet records to the exact ZSB-F13 callable dossiers and write
# callable_facets.json, non_callable_sites.json, unmatched.json and
# summary.json into <out-dir> (default: the repo's committed artifact
# directory).
#
# Provenance gate (runs BEFORE any output byte is written; on mismatch the
# script exits nonzero and writes NOTHING):
#   1. <repo> is a git work tree and <mailbox> resolves to a commit.
#   2. All six frozen input artifacts are extracted from the blobs of THAT
#      commit (never from a mutable working tree), must parse as JSON, and
#      their SHA-256 must match the frozen pins exactly (so only the frozen
#      input content can ever pass), and the commit must then resolve to the
#      frozen mailbox pin ca797b86661a501ec52a2206d69280186d3ec42c exactly.
#   3. The frozen read-only source base 64499df... is extracted from the same
#      git object store and its production Go scope is verified against
#      EVERY producer's declared scope digest: prod-only digest ==
#      the ZSB-E06/E07/E10 prod_go_files_sha256; prod+go.mod+go.sum
#      digest == the ZSB-E09 prod_go_files_sha256 and the ZSB-E10
#      inputs_sha256; go.mod/go.sum hashes == the E07/E08/E10 pins; every
#      producer-declared source base is an ancestor of the frozen base whose
#      diff touches no production Go file.
#   4. astscan.go (Go stdlib only, offline) re-verifies the production digest
#      and emits exact declaration extents; join.py then enforces
#      registry/position agreement and full per-list reconciliation before
#      any artifact byte is written.
#
# Task-private scratch: exactly one mktemp -d directory (TMPDIR-based, never
# a fixed or global path), removed by an EXIT trap. Deterministic output:
# run twice and compare sha256s (see zcode_docs/receipts/ZSB-G05.md).
#
# Usage:
#   ./run.sh [<repo-root>] [<mailbox-commit>] [<out-dir>]
# Example:
#   ./run.sh /work/zcode-wt/G05 ca797b86661a501ec52a2206d69280186d3ec42c "$PWD/out"
set -euo pipefail
export LC_ALL=C

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-ca797b86661a501ec52a2206d69280186d3ec42c}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-G05}"

SOURCE_BASE="64499dfa7abd49c73d9ecd6303c161071d4614cb"
MAILBOX_PIN="ca797b86661a501ec52a2206d69280186d3ec42c"

command -v python3 >/dev/null || { echo "zsb-g05: python3 not found" >&2; exit 1; }
command -v git >/dev/null || { echo "zsb-g05: git not found" >&2; exit 1; }
command -v go >/dev/null || { echo "zsb-g05: go not found" >&2; exit 1; }

if [[ "$(git -C "$REPO" rev-parse --is-inside-work-tree 2>/dev/null)" != "true" ]]; then
	echo "zsb-g05: GATE FAIL: $REPO is not a git work tree" >&2
	exit 1
fi
if ! git -C "$REPO" rev-parse --verify --quiet "${MAILBOX}^{commit}" >/dev/null; then
	echo "zsb-g05: GATE FAIL: mailbox commit ${MAILBOX} not found" >&2
	exit 1
fi

SCRATCH="$(mktemp -d -t zsb-g05-XXXXXX)"
cleanup() { rm -rf "$SCRATCH"; }
trap cleanup EXIT

INPUTS="$SCRATCH/inputs"
SRC="$SCRATCH/src"
mkdir -p "$INPUTS" "$SRC"

# ---- gate 1: the six frozen inputs, extracted from the GIVEN mailbox
# commit's blobs and hash-checked against the frozen pins FIRST; the exact
# mailbox-commit pin is asserted only after the hashes pass (so a tampered
# or missing input is rejected by the hash gate itself).
pin_input() {
	local path="$1" pin="$2"
	mkdir -p "$INPUTS/$(dirname "$path")"
	if ! git -C "$REPO" show "${MAILBOX}:${path}" > "$INPUTS/$path" 2>/dev/null; then
		echo "zsb-g05: GATE FAIL: input missing at ${MAILBOX}: ${path}" >&2
		exit 1
	fi
	local got
	got="$(sha256sum "$INPUTS/$path" | cut -d' ' -f1)"
	if [[ "$got" != "$pin" ]]; then
		echo "zsb-g05: GATE FAIL: hash mismatch for ${path}: got ${got}, pinned ${pin}" >&2
		exit 1
	fi
	python3 -c "import json,sys; json.load(open(sys.argv[1], encoding='utf-8'))" "$INPUTS/$path" \
		|| { echo "zsb-g05: GATE FAIL: ${path} does not parse as JSON" >&2; exit 1; }
}

pin_input zcode_docs/artifacts/ZSB-F13/callables.json \
	0535cf9162864f3dec588219d395624fc8e7ae2ac051c073c18f38353d5c73e4
pin_input zcode_docs/artifacts/ZSB-E06/context-surface.json \
	3c73eb8ce03b8ef71803ed2627bffe6f2f12485debc499c9e88d07ef7abef148
pin_input zcode_docs/artifacts/ZSB-E07/concurrency_index.json \
	7c2b1d756e46b365c4e81d232b49ff913c3b62fc68338aa39f99a41498f22c83
pin_input zcode_docs/artifacts/ZSB-E08/time-index.json \
	e1eea80a364f20cff9023ec65583bd0a49634edab13ab627917abe65307c856d
pin_input zcode_docs/artifacts/ZSB-E09/calls.json \
	4ed06f87c8f9c8831a186f1d3f2588ae97088a41cb2b8980b209ff4d14badf13
pin_input zcode_docs/artifacts/ZSB-E10/json_codec_type_flow.json \
	ef36e353b16fd8d1acff85186a1ceef70250392387330268acc7e91e6762c4d9

MAILBOX_FULL="$(git -C "$REPO" rev-parse "${MAILBOX}^{commit}")"
if [[ "$MAILBOX_FULL" != "$MAILBOX_PIN" ]]; then
	echo "zsb-g05: GATE FAIL: mailbox ${MAILBOX_FULL} != frozen pin ${MAILBOX_PIN} (input hashes matched, commit does not)" >&2
	exit 1
fi

# ---- gate 2: extract the frozen production Go scope at the source base
git -C "$REPO" archive --format=tar "$SOURCE_BASE" go.mod go.sum | tar -x -C "$SRC"
PROD_COUNT=0
while IFS= read -r rel; do
	[[ -z "$rel" ]] && continue
	mkdir -p "$SRC/$(dirname "$rel")"
	git -C "$REPO" show "${SOURCE_BASE}:${rel}" > "$SRC/$rel"
	PROD_COUNT=$((PROD_COUNT + 1))
done < <(git -C "$REPO" ls-tree -r --name-only "$SOURCE_BASE" \
	| grep '\.go$' | grep -v '_test\.go$' \
	| grep -v '^vendor/' | grep -v '^zcode_docs/' || true)

# Verify every producer's declared scope digest against the extracted tree.
ZSB_G05_REPO="$REPO" python3 - "$INPUTS" "$SRC" "$PROD_COUNT" "$SCRATCH/scope-check.json" <<'PY'
import hashlib, json, os, re, subprocess, sys

inputs_root, src, prod_count, out_path = sys.argv[1:5]
prod_count = int(prod_count)
FROZEN = "64499dfa7abd49c73d9ecd6303c161071d4614cb"

def fail(msg):
    print(f"zsb-g05: GATE FAIL: {msg}", file=sys.stderr)
    sys.exit(1)

paths = {
    "ZSB-E06": "zcode_docs/artifacts/ZSB-E06/context-surface.json",
    "ZSB-E07": "zcode_docs/artifacts/ZSB-E07/concurrency_index.json",
    "ZSB-E08": "zcode_docs/artifacts/ZSB-E08/time-index.json",
    "ZSB-E09": "zcode_docs/artifacts/ZSB-E09/calls.json",
    "ZSB-E10": "zcode_docs/artifacts/ZSB-E10/json_codec_type_flow.json",
}
metas = {t: json.load(open(f"{inputs_root}/{p}", encoding="utf-8"))["meta"] for t, p in paths.items()}

# Digest of the extracted scope with the producers' exact recipe:
# sha256 over "relpath\n<content sha256>\n" lines, files sorted; generated
# files (header marker) excluded exactly like the producers did.
gen_re = re.compile(r"^// Code generated .* DO NOT EDIT\.$")
prod = []
for root, _dirs, files in os.walk(src):
    for f in files:
        rel = os.path.relpath(os.path.join(root, f), src).replace(os.sep, "/")
        if not rel.endswith(".go") or rel.endswith("_test.go"):
            continue
        content = open(os.path.join(root, f), "rb").read()
        isgen = False
        for raw in content.split(b"\n"):
            line = raw.decode(errors="replace").strip()
            if line == "":
                continue
            if line.startswith("package "):
                break
            if gen_re.match(line):
                isgen = True
                break
        if not isgen:
            prod.append((rel, content))
prod.sort(key=lambda x: x[0])
buf = b"".join(rel.encode() + b"\n" + hashlib.sha256(c).hexdigest().encode() + b"\n"
               for rel, c in prod)
prod_only = hashlib.sha256(buf).hexdigest()
gomod = open(f"{src}/go.mod", "rb").read()
gosum = open(f"{src}/go.sum", "rb").read()
gomod_sha = hashlib.sha256(gomod).hexdigest()
gosum_sha = hashlib.sha256(gosum).hexdigest()
inputs_digest = hashlib.sha256(
    buf + b"go.mod\n" + gomod_sha.encode() + b"\n" + b"go.sum\n" + gosum_sha.encode() + b"\n"
).hexdigest()

if len(prod) != prod_count:
    fail(f"digest-filtered production file count {len(prod)} != extracted count {prod_count} "
         "(generated-file drift)")

prod_only_declarers = sorted(t for t, m in metas.items()
                             if m.get("prod_go_files_sha256") == prod_only)
prod_plus_declarers = sorted(
    t for t, m in metas.items()
    if m.get("prod_go_files_sha256") == inputs_digest or m.get("inputs_sha256") == inputs_digest)
if set(prod_only_declarers) != {"ZSB-E06", "ZSB-E07", "ZSB-E10"}:
    fail(f"prod-only digest {prod_only} is not exactly the E06/E07/E10 declared "
         f"value; declarers={prod_only_declarers}")
if set(prod_plus_declarers) != {"ZSB-E09", "ZSB-E10"}:
    fail(f"prod+go.mod+go.sum digest {inputs_digest} is not exactly the E09/E10 declared "
         f"value; declarers={prod_plus_declarers}")
for t, m in metas.items():
    if m.get("go_mod_sha256") not in (None, gomod_sha) or m.get("go_sum_sha256") not in (None, gosum_sha):
        fail(f"{t} declared go.mod/go.sum hash disagrees with the frozen source base")
    if m.get("prod_go_file_count") != len(prod):
        fail(f"{t} declared prod_go_file_count {m.get('prod_go_file_count')} != {len(prod)}")
    if m.get("module_path") != "github.com/wcyws/xui":
        fail(f"{t} module_path mismatch")

# Every producer-declared source base must be an ancestor of the frozen base
# whose diff touches no production Go file (docs/sidecar-only drift).
repo = os.environ["ZSB_G05_REPO"]
changed_union = set()
for t, m in metas.items():
    base = m["source_base_commit"]
    out = subprocess.run(["git", "-C", repo, "diff", "--name-only", base, FROZEN],
                         capture_output=True, text=True, check=True).stdout
    changed = [l.strip() for l in out.splitlines() if l.strip()]
    prod_changed = [l for l in changed
                    if l.endswith(".go") and not l.startswith("zcode_docs/")]
    if prod_changed:
        fail(f"{t} declared base {base} to frozen base has production Go changes: {prod_changed}")
    changed_union.update(changed)

scope = {
    "frozen_source_base_commit": FROZEN,
    "prod_go_file_count": len(prod),
    "prod_go_files_sha256": prod_only,
    "prod_only_digest_declared_by": prod_only_declarers,
    "prod_plus_go_mod_go_sum_sha256": inputs_digest,
    "prod_plus_digest_declared_by": {
        "ZSB-E09": "prod_go_files_sha256",
        "ZSB-E10": "inputs_sha256",
    },
    "go_mod_sha256": gomod_sha,
    "go_sum_sha256": gosum_sha,
    "declared_source_base_commits": {t: m["source_base_commit"] for t, m in metas.items()},
    "producer_base_to_frozen_base_changed_paths": sorted(changed_union),
    "conclusion_fact": ("every producer-declared source base is an ancestor of the frozen base "
                        "with no production Go change; the production Go scope at the frozen base "
                        "is byte-identical to every producer's declared scope (digests above)"),
}
with open(out_path, "w", encoding="utf-8") as fh:
    json.dump(scope, fh, sort_keys=True, indent=2)
    fh.write("\n")
PY

PROD_DIGEST="$(python3 -c "import json,sys; print(json.load(open(sys.argv[1]))['prod_go_files_sha256'])" "$SCRATCH/scope-check.json")"

# ---- gate 3: astscan (Go stdlib, offline) over the extracted frozen scope
# (run from inside the tool's own nested module so the repo-root module
# never claims the package; private GOPATH/GOCACHE, no network)
(
	cd "$TOOL_DIR"
	GOFLAGS=-mod=readonly GOTOOLCHAIN=local GOPATH="$SCRATCH/gopath" GOCACHE="$SCRATCH/gocache" \
		go run . --src "$SRC" --module-path "github.com/wcyws/xui" \
		--source-commit "$SOURCE_BASE" --expect-prod-digest "$PROD_DIGEST" \
		--out "$SCRATCH/extents.json"
)

# ---- join (writes the four artifacts only after every check passes)
python3 "$TOOL_DIR/join.py" --inputs-root "$INPUTS" --extents "$SCRATCH/extents.json" \
	--scope-check "$SCRATCH/scope-check.json" --out-dir "$OUT_DIR"

sha256sum "$OUT_DIR/callable_facets.json" "$OUT_DIR/non_callable_sites.json" \
	"$OUT_DIR/unmatched.json" "$OUT_DIR/summary.json"
