#!/usr/bin/env bash
# ZSB-F12 orchestrator.
#
# Nothing is written into the repository checkout that hosts this script
# except the final committed artifacts. All scratch (deps install, clones,
# run outputs) lives in ONE task-private workdir created with mktemp -d per
# invocation and removed on exit -- there are NO fixed/global scratch paths,
# so concurrent invocations and different callers never collide. An external
# deps cache may be supplied via ZSB_F12_DEPS_DIR (optional).
#
# Clones of <source> are made with `git clone --no-local`: the transport
# clone works uniformly whether <source> is a plain checkout (e.g. /work/xui)
# OR a linked worktree (which has no standard origin/refs layout for the
# local-clone hardlink optimization), and shares no object files with the
# live source.
#
# All repo-relative locations (tool dir, default artifact dir) are derived
# from this script's own location (BASH_SOURCE), so the script runs from ANY
# checkout of this repository at ANY HEAD. There is no hard-coded worker path
# and no assertion on the hosting checkout's HEAD; frozen-source provenance is
# enforced by analyze.mjs's gate on the analyzed clone only.
#
# Usage:
#   ./run.sh <source-checkout> <source-commit> <out-dir>
#       Single-run mode: run the provenance-gated analyzer once on the given
#       checkout/commit and write <out-dir>/props_index.json + summary.json.
#
#   ./run.sh proof <source> <commit> [<artifact-dir>]
#       Proof mode: ensure external deps (npm ci from the FROZEN lockfile at
#       <commit>), analyze two independent fresh clones of <source> at
#       <commit>, prove both outputs byte-identical (cmp), then copy them to
#       <artifact-dir> (default: zcode_docs/artifacts/ZSB-F12/ relative to
#       this script's repository root). The frozen source base commit is
#       147231777d3e84e2519df8f27f4166bd506cc8be; the mailbox base recorded
#       in the artifacts is 3ec596f13d83687e4157691b767dabb9d5fd3dee.
#
#   ./run.sh verify <source> <commit> <props-index.json> <summary.json>
#       Verification mode on the FINAL tree: JSON-parse + hash the committed
#       artifacts, independently recompute the input hashes with shell git +
#       sha256sum, and source-check representative direct / barrel-aliased /
#       literal / identifier / expression / shorthand / spread assignment
#       sites (file:line must match the source text at <commit>).
set -euo pipefail

TOOL_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
REPO_ROOT=$(cd -- "$TOOL_DIR/../../.." && pwd -P)
FROZEN_COMMIT=147231777d3e84e2519df8f27f4166bd506cc8be
MAILBOX_BASE=3ec596f13d83687e4157691b767dabb9d5fd3dee

# Task-private scratch workdir (deps + clones + outputs), unique per
# invocation via mktemp -d, removed on exit. No fixed /tmp paths are used.
WORK=$(mktemp -d "${TMPDIR:-/tmp}/zsb-f12.XXXXXXXX")
trap 'rm -rf "$WORK"' EXIT
DEPS_DIR=${ZSB_F12_DEPS_DIR:-$WORK/deps}
NODE_MODULES="$DEPS_DIR/node_modules"
PINNED_TS=5.6.3
TOOL="$TOOL_DIR/analyze.mjs"
DEFAULT_ARTIFACT_DIR="$REPO_ROOT/zcode_docs/artifacts/ZSB-F12"

usage() {
  echo "usage: $0 <source-checkout> <source-commit> <out-dir>" >&2
  echo "       $0 proof <source> <commit> [<artifact-dir>]" >&2
  echo "       $0 verify <source> <commit> <props-index.json> <summary.json>" >&2
}

command -v node >/dev/null || { echo "node not found" >&2; exit 1; }
command -v npm  >/dev/null || { echo "npm not found"  >&2; exit 1; }

install_deps() { # install_deps <source-repo-containing-FROZEN_COMMIT>
  local from="$1"
  echo ">> installing frozen lockfile deps into $DEPS_DIR (external; source objects: $from)"
  rm -rf "$DEPS_DIR"; mkdir -p "$DEPS_DIR"
  git -C "$from" show "$FROZEN_COMMIT:web/package.json"      > "$DEPS_DIR/package.json"
  git -C "$from" show "$FROZEN_COMMIT:web/package-lock.json" > "$DEPS_DIR/package-lock.json"
  ( cd "$DEPS_DIR" && npm ci --no-audit --no-fund )
  local v
  v=$(node -e "console.log(require('$NODE_MODULES/typescript/package.json').version)")
  [[ "$v" == "$PINNED_TS" ]] || { echo "typescript $v != pinned $PINNED_TS" >&2; exit 1; }
  echo "typescript $v (pinned by frozen web/package-lock.json)"
}

ensure_deps() { # ensure_deps <source-repo-containing-FROZEN_COMMIT>
  if [[ ! -d "$NODE_MODULES/typescript" ]]; then
    install_deps "$1"
  else
    local v
    v=$(node -e "console.log(require('$NODE_MODULES/typescript/package.json').version)")
    [[ "$v" == "$PINNED_TS" ]] || { echo "typescript $v != pinned $PINNED_TS" >&2; exit 1; }
  fi
}

fresh_clone() { # fresh_clone <source> <dir> <commit>
  local src="$1" dir="$2" commit="$3"
  rm -rf "$dir"
  # --no-local: works from a plain checkout AND from a linked worktree (no
  # origin/refs assumptions), and never hardlink-shares objects with the
  # live source repository.
  git clone -q --no-local "$src" "$dir"
  git -C "$dir" checkout -q --detach "$commit"
  git -C "$dir" rev-parse HEAD >/dev/null
}

run_once() { # run_once <clone-dir> <commit> <out-dir>
  node "$TOOL" \
    -source "$1" \
    -source-commit "$2" \
    -mailbox-base "$MAILBOX_BASE" \
    -node-modules "$NODE_MODULES" \
    -out "$3/props_index.json" \
    -out-summary "$3/summary.json" >/dev/null
  sha256sum "$3/props_index.json" "$3/summary.json"
}

# ---------------------------------------------------------------- proof mode
if [[ "${1:-}" == "proof" ]]; then
  [[ $# -ge 3 && $# -le 4 ]] || { usage; exit 1; }
  SRC_REPO="$2"; PROOF_COMMIT="$3"; ARTIFACT_DIR="${4:-$DEFAULT_ARTIFACT_DIR}"

  ensure_deps "$SRC_REPO"

  out_a="$WORK/outA"; out_b="$WORK/outB"
  mkdir -p "$out_a" "$out_b"

  echo ">> fresh clone A of $SRC_REPO at $PROOF_COMMIT"
  fresh_clone "$SRC_REPO" "$WORK/runA" "$PROOF_COMMIT"
  echo ">> fresh clone B of $SRC_REPO at $PROOF_COMMIT"
  fresh_clone "$SRC_REPO" "$WORK/runB" "$PROOF_COMMIT"

  echo ">> run A"
  run_once "$WORK/runA" "$PROOF_COMMIT" "$out_a"
  echo ">> run B"
  run_once "$WORK/runB" "$PROOF_COMMIT" "$out_b"

  echo "================ ZSB-F12 two-run proof ================"
  sha_a=$(sha256sum "$out_a/props_index.json" | awk '{print $1}')
  sha_b=$(sha256sum "$out_b/props_index.json" | awk '{print $1}')
  sum_a=$(sha256sum "$out_a/summary.json" | awk '{print $1}')
  sum_b=$(sha256sum "$out_b/summary.json" | awk '{print $1}')
  echo "run1 props_index sha256: $sha_a"
  echo "run2 props_index sha256: $sha_b"
  echo "run1 summary     sha256: $sum_a"
  echo "run2 summary     sha256: $sum_b"
  if cmp -s "$out_a/props_index.json" "$out_b/props_index.json" \
     && cmp -s "$out_a/summary.json" "$out_b/summary.json"; then
    echo "MATCH: byte-identical (cmp) for both artifacts"
    mkdir -p "$ARTIFACT_DIR"
    cp "$out_a/props_index.json" "$ARTIFACT_DIR/props_index.json"
    cp "$out_a/summary.json" "$ARTIFACT_DIR/summary.json"
    echo "artifacts written: $ARTIFACT_DIR/props_index.json ($sha_a), summary.json ($sum_a)"
  else
    echo "MISMATCH: NOT byte-identical" >&2
    cmp "$out_a/props_index.json" "$out_b/props_index.json" | head -5 || true
    cmp "$out_a/summary.json" "$out_b/summary.json" | head -5 || true
    exit 1
  fi
  echo "======================================================="
  exit 0
fi

# -------------------------------------------------------------- verify mode
if [[ "${1:-}" == "verify" ]]; then
  [[ $# -eq 5 ]] || { usage; exit 1; }
  SRC_REPO="$2"; VCOMMIT="$3"; PROPS="$4"; SUMMARY="$5"

  echo "================ ZSB-F12 verify on final tree ================"
  # (1) artifacts parse + hash
  node -e '
    const fs = require("fs");
    const p = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
    const s = JSON.parse(fs.readFileSync(process.argv[2], "utf8"));
    if (p.meta.task_id !== "ZSB-F12") throw new Error("props_index task_id");
    if (s.task_id !== "ZSB-F12") throw new Error("summary task_id");
    if (p.meta.source_base_commit !== process.argv[3]) throw new Error("source_base_commit");
    if (p.meta.mailbox_base_commit !== process.argv[4]) throw new Error("mailbox_base_commit");
    const crypto = require("crypto");
    const sha = crypto.createHash("sha256").update(fs.readFileSync(process.argv[1])).digest("hex");
    if (sha !== s.props_index_sha256) throw new Error("summary.props_index_sha256 mismatch");
    console.log("parse+hash: OK (task ids, source base, mailbox base, cross-hash)");
  ' "$PROPS" "$SUMMARY" "$FROZEN_COMMIT" "$MAILBOX_BASE"

  # (2) independent input-hash recompute (shell git + sha256sum only)
  clone="$WORK/verify-clone"
  fresh_clone "$SRC_REPO" "$clone" "$VCOMMIT"
  {
    for f in $(git -C "$clone" ls-tree -r --name-only "$VCOMMIT" \
        -- web/src web/tsconfig.json web/tsconfig.app.json web/tsconfig.node.json \
           web/package.json web/package-lock.json \
        | grep -E '^web/src/.*\.(ts|tsx)$|^web/tsconfig.*\.json$|^web/package(-lock)?\.json$' | sort); do
      webrel=${f#web/}
      sha=$(git -C "$clone" show "$VCOMMIT:$f" | sha256sum | awk '{print $1}')
      printf '%s\n%s\n' "$webrel" "$sha"
    done
  } > "$clone/input-records.txt"
  shell_input_sha=$( (cat "$clone/input-records.txt"; printf '') | node -e '
    let s=""; process.stdin.on("data",(d)=>(s+=d));
    process.stdin.on("end",()=>{
      const crypto=require("crypto");
      console.log(crypto.createHash("sha256").update(s,"utf8").digest("hex"));
    });')
  artifact_input_sha=$(node -e '
    const p=JSON.parse(require("fs").readFileSync(process.argv[1],"utf8"));
    console.log(p.meta.input_sha256);' "$PROPS")
  echo "input_sha256 (artifact)  : $artifact_input_sha"
  echo "input_sha256 (shell redo): $shell_input_sha"
  [[ "$artifact_input_sha" == "$shell_input_sha" ]] || { echo "input hash mismatch" >&2; exit 1; }
  n_files=$(wc -l < "$clone/input-records.txt")
  echo "input records: $((n_files / 2)) files -- OK"

  # (3) representative source-checks (file:line must match source text)
  node -e '
    const fs = require("fs");
    const p = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
    const out = [];
    const L = p.local_assignment_sites;
    const ALL = p.local_assignment_sites.concat(
      p.intrinsic_sites, p.external_sites, p.unresolved_tag_sites, p.dynamic_tag_sites
    );
    const byKind = (k) => ALL.find((s) => s.assignment_kind === k) || null;
    const reps = [
      ["direct_local_identifier", L.find((s) => s.binding === "direct_import" && s.assignment_kind === "identifier")],
      ["barrel_aliased_literal", L.find((s) => s.binding === "reexport_import" && s.assignment_kind === "literal")],
      ["barrel_aliased_identifier", L.find((s) => s.binding === "reexport_import" && s.assignment_kind === "identifier")],
      ["same_file_expression", L.find((s) => s.binding === "same_file" && s.assignment_kind === "expression")],
      ["literal", byKind("literal")],
      ["identifier", byKind("identifier")],
      ["expression", byKind("expression")],
      ["shorthand", byKind("shorthand")],
      ["spread", byKind("spread")],
      ["dynamic", byKind("dynamic")],
      ["intrinsic_context", p.intrinsic_sites[0] || null],
      ["external_context", p.external_sites[0] || null],
    ];
    for (const [label, s] of reps) {
      if (!s) { out.push({ label, absent: true }); continue; }
      out.push({
        label,
        file: s.file, line: s.line, column: s.column,
        tag: s.tag, attribute: s.attribute || null,
        assignment_kind: s.assignment_kind,
        binding: s.binding || null,
        component_key: s.component_key || null,
        expect_contains: s.value_text || s.expression_text || s.spread_expression_text
          || (s.identifier_name ? s.identifier_name : null) || s.attribute || s.tag,
      });
    }
    fs.writeFileSync(process.argv[2], JSON.stringify(out, null, 2) + "\n");
  ' "$PROPS" "$clone/reps.json"

  fail=0
  node -e '
    const fs = require("fs");
    const { execFileSync } = require("child_process");
    const reps = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
    const clone = process.argv[2];
    const commit = process.argv[3];
    let fails = 0;
    for (const r of reps) {
      if (r.absent) {
        console.log("  [absent ] " + r.label + ": no such site in this base (expected for spread/dynamic if 0)");
        continue;
      }
      const line = execFileSync("git", ["-C", clone, "show", commit + ":web/" + r.file], {
        maxBuffer: 64 * 1024 * 1024,
      }).toString("utf8").split("\n")[r.line - 1] || "";
      const ok = line.includes(r.expect_contains);
      console.log(
        (ok ? "  [ok     ] " : "  [FAIL   ] ") + r.label + ": " + r.file + ":" + r.line +
        " (" + r.assignment_kind + (r.binding ? ", " + r.binding : "") + ")" +
        (r.attribute ? " attr=" + r.attribute : "") +
        " expect~\"" + String(r.expect_contains).slice(0, 60) + "\""
      );
      if (!ok) fails++;
    }
    if (fails) process.exit(1);
  ' "$clone/reps.json" "$clone" "$VCOMMIT" || fail=1

  # (4) spread-site absence cross-check with a plain text scan of .tsx files
  #     (a JSX spread is lexically `{ ...expr }` inside a tag; object spreads
  #     in value position live in .ts files and are not JSX sites)
  spread_tsx=$( { git -C "$clone" grep -nE '\{[[:space:]]*\.\.\.' "$VCOMMIT" -- 'web/src/**/*.tsx' || true; } | wc -l)
  spread_json=$(node -e '
    const p=JSON.parse(require("fs").readFileSync(process.argv[1],"utf8"));
    console.log((p.meta.counts.assignment_sites_by_kind.spread || 0));' "$PROPS")
  echo "spread sites (artifact): $spread_json ; JSX-spread-shaped text matches in web/src/**/*.tsx: $spread_tsx"
  [[ "$spread_json" == "$spread_tsx" ]] || { echo "spread cross-check mismatch" >&2; exit 1; }

  if [[ "$fail" != "0" ]]; then
    echo "source-check FAILURES" >&2
    exit 1
  fi
  echo "==============================================================="
  exit 0
fi

# ---------------------------------------------------------------- single run
if [[ $# -eq 3 ]]; then
  SRC="$1"; COMMIT="$2"; OUTDIR="$3"
  ensure_deps "$SRC"
  mkdir -p "$OUTDIR"
  run_once "$SRC" "$COMMIT" "$OUTDIR"
  exit 0
fi

usage
exit 1
