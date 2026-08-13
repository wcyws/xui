#!/usr/bin/env bash
# ZSB-R05 xnode help/version snapshot runner.
#
# Reads ONLY from a pre-built xnode binary (the binary itself lives OUTSIDE the
# repository, under /root/r05-build). Invokes ONLY the spec-allowlisted, purely
# read-only forms: help, -h, --help, version, -v, --version.
# It NEVER calls init/upgrade/detect or any stateful path.
#
# For each invocation it records, across two consecutive runs:
#   - argv (exact argument vector)
#   - exit code
#   - stdout content + sha-256
#   - stderr content + sha-256
# Two consecutive runs MUST be byte-identical (determinism proof).
#
# Usage: run_snapshots.sh <xnode-binary> <source-commit> <go-version> <binary-sha256> <out-dir>
set -u

BIN="${1:?xnode binary required}"
SOURCE_COMMIT="${2:?source commit required}"
GO_VERSION="${3:?go version required}"
BIN_SHA256="${4:?binary sha256 required}"
OUT_DIR="${5:?output dir required}"

if [ ! -x "$BIN" ]; then
  echo "fatal: binary not executable: $BIN" >&2
  exit 2
fi

INV_DIR="$OUT_DIR/invocations"
mkdir -p "$INV_DIR"

# Allowlisted invocations. Each entry: <name>|<arg1>
# These map to the read-only help/version branches of cmd/xnode.run().
INVOCATIONS=(
  "help|help"
  "short-h|-h"
  "long-help|--help"
  "version|version"
  "short-v|-v"
  "long-version|--version"
)

run_once() {
  # $1 label, $2 run-index, $3.. argv
  local label="$1"; shift
  local ridx="$1"; shift
  local out="$INV_DIR/$label/run${ridx}.stdout"
  local err="$INV_DIR/$label/run${ridx}.stderr"
  local meta="$INV_DIR/$label/run${ridx}.meta.txt"
  mkdir -p "$INV_DIR/$label"

  "$BIN" "$@" >"$out" 2>"$err"
  local code=$?
  local out_sha err_sha
  out_sha=$(sha256sum "$out" | awk '{print $1}')
  err_sha=$(sha256sum "$err" | awk '{print $1}')
  {
    echo "label=$label"
    echo "run_index=$ridx"
    printf 'argv=%s\n' "$*"
    printf 'argv[0]=%s\n' "$(basename "$BIN")"
    local i=1
    for a in "$@"; do
      printf 'argv[%d]=%s\n' "$i" "$a"
      i=$((i+1))
    done
    printf 'argc=%d\n' "$#"
    echo "exit_code=$code"
    echo "stdout_sha256=$out_sha"
    echo "stderr_sha256=$err_sha"
    echo "stdout_bytes=$(wc -c <"$out" | tr -d ' ')"
    echo "stderr_bytes=$(wc -c <"$err" | tr -d ' ')"
  } > "$meta"
  echo "$code"
}

declare -A first_out_sha first_err_sha first_code
declare -A second_out_sha second_err_sha second_code
ALL_IDENTICAL=1

for entry in "${INVOCATIONS[@]}"; do
  label="${entry%%|*}"
  arg="${entry##*|}"
  c1=$(run_once "$label" 1 "$arg")
  c2=$(run_once "$label" 2 "$arg")
  first_code["$label"]=$c1
  second_code["$label"]=$c2
  first_out_sha["$label"]=$(awk -F= '$1=="stdout_sha256"{print $2}' "$INV_DIR/$label/run1.meta.txt")
  first_err_sha["$label"]=$(awk -F= '$1=="stderr_sha256"{print $2}' "$INV_DIR/$label/run1.meta.txt")
  second_out_sha["$label"]=$(awk -F= '$1=="stdout_sha256"{print $2}' "$INV_DIR/$label/run2.meta.txt")
  second_err_sha["$label"]=$(awk -F= '$1=="stderr_sha256"{print $2}' "$INV_DIR/$label/run2.meta.txt")
done

# Determinism report
{
  echo "# ZSB-R05 determinism report"
  echo "binary=$BIN"
  echo "binary_sha256=$BIN_SHA256"
  echo "source_commit=$SOURCE_COMMIT"
  echo "go_version=$GO_VERSION"
  echo
  printf '%-14s %-12s %-12s %-66s %-66s %s\n' "label" "exit_run1" "exit_run2" "stdout_sha256_run1" "stdout_sha256_run2" "byte_identical"
  for entry in "${INVOCATIONS[@]}"; do
    label="${entry%%|*}"
    identical="yes"
    if [ "${first_out_sha[$label]}" != "${second_out_sha[$label]}" ] \
       || [ "${first_err_sha[$label]}" != "${second_err_sha[$label]}" ] \
       || [ "${first_code[$label]}" != "${second_code[$label]}" ]; then
      identical="NO"
      ALL_IDENTICAL=0
    fi
    printf '%-14s %-12s %-12s %-66s %-66s %s\n' \
      "$label" "${first_code[$label]}" "${second_code[$label]}" \
      "${first_out_sha[$label]}" "${second_out_sha[$label]}" "$identical"
  done
  echo
  if [ "$ALL_IDENTICAL" = "1" ]; then
    echo "RESULT=all_runs_byte_identical"
  else
    echo "RESULT=DETERMINISM_FAILURE"
  fi
} > "$OUT_DIR/determinism.md"

# Per-invocation manifest (machine-readable summary)
{
  echo "{"
  echo "  \"binary_sha256\": \"$BIN_SHA256\","
  echo "  \"source_commit\": \"$SOURCE_COMMIT\","
  echo "  \"go_version\": \"$GO_VERSION\","
  echo "  \"invocations\": ["
  n=0
  for entry in "${INVOCATIONS[@]}"; do
    label="${entry%%|*}"
    arg="${entry##*|}"
    n=$((n+1))
    out_sha="${first_out_sha[$label]}"
    err_sha="${first_err_sha[$label]}"
    code="${first_code[$label]}"
    out_bytes=$(wc -c <"$INV_DIR/$label/run1.stdout" | tr -d ' ')
    err_bytes=$(wc -c <"$INV_DIR/$label/run1.stderr" | tr -d ' ')
    comma=""
    [ $n -lt ${#INVOCATIONS[@]} ] && comma=","
    echo "    {"
    echo "      \"label\": \"$label\","
    echo "      \"argv\": [\"xnode\", \"$arg\"],"
    echo "      \"exit_code\": $code,"
    echo "      \"stdout_sha256\": \"$out_sha\","
    echo "      \"stdout_bytes\": $out_bytes,"
    echo "      \"stderr_sha256\": \"$err_sha\","
    echo "      \"stderr_bytes\": $err_bytes,"
    echo "      \"deterministic\": $([ "${first_out_sha[$label]}" = "${second_out_sha[$label]}" ] && [ "${first_err_sha[$label]}" = "${second_err_sha[$label]}" ] && [ "$code" = "${second_code[$label]}" ] && echo true || echo false)"
    echo "    }$comma"
  done
  echo "  ],"
  echo "  \"all_deterministic\": $([ "$ALL_IDENTICAL" = "1" ] && echo true || echo false)"
  echo "}"
} > "$OUT_DIR/manifest.json"

echo "RESULT=$ALL_IDENTICAL"
