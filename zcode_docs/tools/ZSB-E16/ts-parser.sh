#!/usr/bin/env bash
# ZSB-E16 shared helper: provide the FROZEN real TS/TSX parser package.
#
# analyze.mjs syntax-gates every .ts/.tsx input with the real TypeScript
# parser, and only accepts exactly the version pinned by the frozen
# web/package-lock.json at the read-only source base commit
# (772d0bb93401e62d52b9eaa272c89b810f413de6 -> node_modules/typescript
# 5.6.3, lockfileVersion 3, with registry sha512 integrity).
#
# This helper reads that pin straight from the frozen lockfile, downloads the
# exact tarball (npm pack), VERIFIES its sha512 against the frozen lockfile
# integrity value, installs it into a scratch cache OUTSIDE the repository
# (default /tmp/zsb-e16-ts-cache/typescript-<version>; override with
# ZSB_E16_TS_CACHE), and echoes the resulting node_modules directory path on
# stdout for use as the analyzer's 4th argument.
#
# Nothing is committed and no product dependency is added. An already-verified
# cache is reused without touching the network.
#
# Env:
#   ZSB_E16_SOURCE   frozen source checkout (default /work/zcode-wt/src-E)
#   ZSB_E16_COMMIT   frozen source commit  (default 772d0bb934…de6)
#   ZSB_E16_TS_CACHE scratch cache dir     (default /tmp/zsb-e16-ts-cache)
#
# Sourced by run.sh, gate-mismatch-test.sh (optional) and
# invalid-syntax-reject.sh; safe to source multiple times.
zsb_e16_ts_parser_dir() {
  local source="${ZSB_E16_SOURCE:-/work/zcode-wt/src-E}"
  local commit="${ZSB_E16_COMMIT:-772d0bb93401e62d52b9eaa272c89b810f413de6}"

  command -v node >/dev/null || { echo "node not found" >&2; return 1; }
  command -v npm  >/dev/null || { echo "npm not found"  >&2; return 1; }

  # exact pin (version + integrity) from the frozen web/package-lock.json
  local pin
  pin="$(git -C "$source" show "$commit:web/package-lock.json" | node -e '
    let s = "";
    process.stdin.on("data", (d) => (s += d));
    process.stdin.on("end", () => {
      const j = JSON.parse(s);
      const p = j.packages && j.packages["node_modules/typescript"];
      if (!p || !p.version || !p.integrity) {
        console.error("typescript not pinned with version+integrity in frozen web/package-lock.json");
        process.exit(1);
      }
      console.log(p.version + " " + p.integrity);
    });
  ')" || return 1
  local ver integ
  ver="${pin%% *}"
  integ="${pin#* }"

  local cache="${ZSB_E16_TS_CACHE:-/tmp/zsb-e16-ts-cache}"
  local dir="$cache/typescript-$ver"
  local marker="$dir/.zsb-e16-verified"
  local installed
  installed="$dir/node_modules/typescript/package.json"

  # reuse an already-verified cache (version re-checked from package.json)
  if [[ -f "$marker" && -f "$installed" ]] \
     && [[ "$(node -p 'require(process.argv[1] + "/package.json").version' "$dir/node_modules/typescript" 2>/dev/null)" == "$ver" ]]; then
    printf '%s\n' "$dir/node_modules"
    return 0
  fi

  rm -rf "$dir"
  mkdir -p "$dir"
  local tmp
  tmp="$(mktemp -d "$dir/pack.XXXXXX")" || return 1

  # download the exact tarball and verify sha512 against the frozen lockfile
  if ! npm pack --silent "typescript@$ver" --pack-destination "$tmp" >/dev/null; then
    echo "ZSB-E16 ts-parser: npm pack typescript@$ver failed" >&2
    rm -rf "$tmp" "$dir"
    return 1
  fi
  local tgz
  tgz="$(ls -1 "$tmp"/typescript-*.tgz 2>/dev/null | head -1)"
  if [[ -z "$tgz" ]]; then
    echo "ZSB-E16 ts-parser: tarball not found after npm pack" >&2
    rm -rf "$tmp" "$dir"
    return 1
  fi
  local got
  got="$(node -e '
    const c = require("crypto"), f = require("fs");
    const h = c.createHash("sha512").update(f.readFileSync(process.argv[1])).digest("base64");
    console.log("sha512-" + h);
  ' "$tgz")" || { rm -rf "$tmp" "$dir"; return 1; }
  if [[ "$got" != "$integ" ]]; then
    echo "ZSB-E16 ts-parser: tarball integrity $got != frozen lockfile pin $integ" >&2
    rm -rf "$tmp" "$dir"
    return 1
  fi

  # install from the locally verified tarball only (no further network use)
  if ! npm install --prefix "$dir" --no-audit --no-fund --silent "$tgz" >/dev/null; then
    echo "ZSB-E16 ts-parser: npm install of verified tarball failed" >&2
    rm -rf "$tmp" "$dir"
    return 1
  fi
  rm -rf "$tmp"

  local gotver
  gotver="$(node -p 'require(process.argv[1] + "/package.json").version' "$dir/node_modules/typescript" 2>/dev/null)" \
    || { rm -rf "$dir"; return 1; }
  if [[ "$gotver" != "$ver" ]]; then
    echo "ZSB-E16 ts-parser: installed typescript $gotver != frozen pin $ver" >&2
    rm -rf "$dir"
    return 1
  fi
  touch "$marker"
  printf '%s\n' "$dir/node_modules"
}
