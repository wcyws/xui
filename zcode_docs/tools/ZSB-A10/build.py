#!/usr/bin/env python3
"""ZSB-A10 — Index direct-dependency NOTICE evidence (per-field license tuples).

Mechanically lists direct Go and web dependencies, their locked versions, upstream
identifiers and raw license-file evidence, read only from the frozen source-base
files (``go.mod``, ``go.sum``, ``web/package.json``, ``web/package-lock.json``).
No dependency is added, upgraded, or audited; no production NOTICE is generated.

License evidence for every direct dependency is the tuple
``{license_file_path, license_sha256, evidence_url}`` collected at the dependency's
EXACT locked version:

- Go modules: the module zip at the pinned version is fetched from
  ``https://proxy.golang.org/<module>/@v/<version>.zip`` and verified against the
  frozen ``go.sum`` ``h1:`` dirhash before any file is read from it.
- Web packages: the tarball at the lockfile ``resolved`` URL is fetched and its
  sha512 verified against the lockfile ``integrity`` value before any file is read.

The license-family file at the module/package root is selected mechanically
(alphabetically first match of license/copying/copyright/notice/patents names).
No legal or license-classification inference is made anywhere. On any fetch,
metadata, or verification failure EACH unavailable tuple field is set to the
literal string ``unknown`` (never a single generic unknown, never a guess).

Two stages:

- ``collect`` (networked, run once): fetches evidence at exact locked versions and
  writes a committed evidence directory (``manifest.json`` + raw license files).
  Raw archive downloads go to an out-of-repo cache.
- ``build`` (offline, deterministic): reads only the frozen source-base files and
  the committed evidence directory, re-hashes the raw license files, and emits the
  artifacts and receipt. Re-running ``build`` never alters source and produces
  byte-identical output.
"""
from __future__ import annotations

import argparse
import base64
import hashlib
import io
import json
import os
import re
import subprocess
import sys
import tarfile
import urllib.request
import zipfile

FILES = {
    "go.mod": "go.mod",
    "go.sum": "go.sum",
    "package.json": "web/package.json",
    "package-lock.json": "web/package-lock.json",
}
REQ_RE = re.compile(r"^\s*(\S+)\s+(v\S+)(\s+//\s*indirect)?\s*$")
# Mechanical license-family file name matcher (no classification inference).
LICENSE_NAME_RE = re.compile(
    r"^(licen[cs]e|copying|copyright|notice|patents)([._\-].*)?$", re.IGNORECASE
)
FETCH_TIMEOUT = 120
MANIFEST_SCHEMA = "zsb-a10-license-evidence/2"


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def jdump(obj) -> str:
    return json.dumps(obj, ensure_ascii=False, indent=2, sort_keys=True) + "\n"


def unknown_tuple(reason: str) -> dict:
    """Explicit per-field unknown for every unavailable evidence field."""
    return {
        "license_file_path": "unknown",
        "license_sha256": "unknown",
        "evidence_url": "unknown",
        "fetch_status": "failed",
        "failure_reason": reason,
        "license_candidates": "unknown",
        "artifact_verification": "unknown",
        "raw_file": None,
    }


# ---------------------------------------------------------------- go.mod/go.sum


def parse_go_direct(gomod: str):
    """Return list of {module, version} for direct (non-indirect) requires."""
    direct = []
    in_require = False
    for line in gomod.splitlines():
        s = line.strip()
        if s.startswith("require ("):
            in_require = True
            continue
        if in_require and s == ")":
            in_require = False
            continue
        if in_require:
            m = REQ_RE.match(line)
            if m and not m.group(3):  # no // indirect
                direct.append({"module": m.group(1), "version": m.group(2)})
            continue
        m = re.match(r"^require\s+(\S+)\s+(v\S+)(\s+//\s*indirect)?\s*$", line)
        if m and not m.group(3):
            direct.append({"module": m.group(1), "version": m.group(2)})
    seen, out = set(), []
    for d in direct:
        if d["module"] not in seen:
            seen.add(d["module"])
            out.append(d)
    return out


def go_sum_h1(gosum: str):
    """Map 'module version' -> 'h1:...' dirhash from the frozen go.sum."""
    h1 = {}
    for line in gosum.splitlines():
        parts = line.split()
        if len(parts) == 3 and parts[2].startswith("h1:"):
            h1[f"{parts[0]} {parts[1]}"] = parts[2]
    return h1


def hash1_zip(zf: zipfile.ZipFile) -> str:
    """Go module dirhash (golang.org/x/mod/sumdb/dirhash.Hash1 over a zip).

    Faithful re-implementation of the authoritative algorithm: one line per zip
    entry, entries sorted by name, each line is
    ``<hex sha256 of content>  <entry name>\\n``; result is
    ``h1:`` + base64(sha256(concatenated lines)).
    """
    entries = sorted(((i.filename, zf.read(i)) for i in zf.infolist()),
                     key=lambda e: e[0].encode())
    h = hashlib.sha256()
    for name, data in entries:
        if "\n" in name:
            raise ValueError("dirhash: filenames with newlines are not supported")
        h.update(("%s  %s\n" % (hashlib.sha256(data).hexdigest(), name)).encode())
    return "h1:" + base64.b64encode(h.digest()).decode()


# ------------------------------------------------------------- evidence helpers


def root_license_candidates(names, root_prefix):
    """Deterministic license-family file candidates at the archive root.

    ``root_prefix`` is the module directory prefix inside a Go module zip, or
    ``package/`` for an npm tarball. Returns names relative to that root,
    sorted; the selected evidence file is always the alphabetically first one.
    """
    out = []
    for n in names:
        if not n.startswith(root_prefix):
            continue
        rel = n[len(root_prefix):]
        if not rel or "/" in rel:
            continue
        if LICENSE_NAME_RE.match(rel):
            out.append(rel)
    return sorted(set(out), key=lambda s: s.encode())


def fetch(url: str, cache_dir: str) -> bytes:
    path = os.path.join(cache_dir, hashlib.sha256(url.encode()).hexdigest())
    if os.path.exists(path):
        with open(path, "rb") as fh:
            return fh.read()
    data = urllib.request.urlopen(url, timeout=FETCH_TIMEOUT).read()
    os.makedirs(cache_dir, exist_ok=True)
    tmp = path + ".tmp"
    with open(tmp, "wb") as fh:
        fh.write(data)
    os.replace(tmp, path)
    return data


# ---------------------------------------------------------------------- collect


def collect_go(dep: dict, expected_h1, evidence_dir: str, cache_dir: str) -> dict:
    mod, ver = dep["module"], dep["version"]
    zip_url = f"https://proxy.golang.org/{mod}/@v/{ver}.zip"
    entry = {
        "module": mod,
        "version": ver,
        "zip_url": zip_url,
        "expected_go_sum_h1": expected_h1,
    }
    try:
        data = fetch(zip_url, cache_dir)
        zf = zipfile.ZipFile(io.BytesIO(data))
        computed = hash1_zip(zf)
        entry["zip_sha256"] = sha256(data)
        entry["computed_h1"] = computed
        verified = (expected_h1 is not None and computed == expected_h1)
        entry["zip_verified_against_go_sum"] = verified
        if not verified:
            entry.update(unknown_tuple(
                "fetched module zip dirhash does not match frozen go.sum h1 "
                "(or no go.sum h1 entry); evidence not attributable to the "
                "exact locked version"))
            return entry
        root_prefix = f"{mod}@{ver}/"
        candidates = root_license_candidates(zf.namelist(), root_prefix)
        entry["license_candidates"] = candidates
        if not candidates:
            entry.update(unknown_tuple(
                "no license-family file at module root of verified zip"))
            return entry
        chosen = candidates[0]
        content = zf.read(root_prefix + chosen)
        rel_dir = os.path.join("raw", "go", mod.replace("/", "_") + "@" + ver)
        entry["raw_file"] = os.path.join(rel_dir, chosen)
        os.makedirs(os.path.join(evidence_dir, rel_dir), exist_ok=True)
        with open(os.path.join(evidence_dir, entry["raw_file"]), "wb") as fh:
            fh.write(content)
        entry.update({
            "license_file_path": chosen,
            "license_sha256": sha256(content),
            "evidence_url": zip_url,
            "artifact_verification": {
                "method": "go.sum h1 dirhash (golang.org/x/mod sumdb/dirhash Hash1)",
                "expected": expected_h1,
                "computed": computed,
                "match": True,
            },
            "fetch_status": "ok",
            "failure_reason": None,
        })
        return entry
    except Exception as exc:  # network / metadata failure -> explicit unknowns
        entry.update(unknown_tuple(f"fetch/verify failed: {type(exc).__name__}: {exc}"))
        return entry


def collect_web(dep: dict, evidence_dir: str, cache_dir: str) -> dict:
    name, ver = dep["name"], dep["lock_version"]
    url = dep["resolved_url"]
    integrity = dep["lock_integrity"]
    entry = {
        "name": name,
        "lock_version": ver,
        "tarball_url": url,
        "expected_integrity": integrity,
    }
    try:
        if url == "unknown" or ver == "unknown" or integrity == "unknown":
            entry.update(unknown_tuple(
                "lockfile missing resolved/integrity/version metadata"))
            return entry
        data = fetch(url, cache_dir)
        entry["tarball_sha256"] = sha256(data)
        algo, b64 = integrity.split("-", 1)
        computed = base64.b64encode(hashlib.new(algo, data).digest()).decode()
        verified = (computed == b64)
        entry["computed_integrity"] = f"{algo}-{computed}"
        entry["tarball_verified_against_lockfile"] = verified
        if not verified:
            entry.update(unknown_tuple(
                "fetched tarball integrity does not match lockfile integrity; "
                "evidence not attributable to the exact locked version"))
            return entry
        tf = tarfile.open(fileobj=io.BytesIO(data), mode="r:*")
        names = [m.name for m in tf.getmembers() if m.isfile()]
        candidates = root_license_candidates(names, "package/")
        entry["license_candidates"] = candidates
        if not candidates:
            entry.update(unknown_tuple(
                "no license-family file at package root of verified tarball"))
            return entry
        chosen = candidates[0]
        content = tf.extractfile("package/" + chosen).read()
        rel_dir = os.path.join("raw", "web", f"{name}@{ver}")
        entry["raw_file"] = os.path.join(rel_dir, chosen)
        os.makedirs(os.path.join(evidence_dir, rel_dir), exist_ok=True)
        with open(os.path.join(evidence_dir, entry["raw_file"]), "wb") as fh:
            fh.write(content)
        entry.update({
            "license_file_path": chosen,
            "license_sha256": sha256(content),
            "evidence_url": url,
            "artifact_verification": {
                "method": "package-lock.json integrity (" + algo + ")",
                "expected": integrity,
                "computed": f"{algo}-{computed}",
                "match": True,
            },
            "fetch_status": "ok",
            "failure_reason": None,
        })
        return entry
    except Exception as exc:  # network / metadata failure -> explicit unknowns
        entry.update(unknown_tuple(f"fetch/verify failed: {type(exc).__name__}: {exc}"))
        return entry


def cmd_collect(ns) -> int:
    blobs = {k: git(ns.repo, ["show", f"{ns.source_base}:{v}"]) for k, v in FILES.items()}
    gomod = blobs["go.mod"].decode("utf-8")
    gosum = blobs["go.sum"].decode("utf-8")
    pj = json.loads(blobs["package.json"].decode("utf-8"))
    lock = json.loads(blobs["package-lock.json"].decode("utf-8"))

    h1map = go_sum_h1(gosum)
    go_entries = []
    for d in parse_go_direct(gomod):
        go_entries.append(collect_go(
            d, h1map.get(f"{d['module']} {d['version']}"), ns.evidence_dir, ns.cache))

    lock_packages = lock.get("packages", {})
    web_entries = []
    for name in sorted(pj.get("dependencies", {})):
        meta = lock_packages.get(f"node_modules/{name}", {})
        dep = {
            "name": name,
            "lock_version": meta.get("version", "unknown"),
            "resolved_url": meta.get("resolved") or "unknown",
            "lock_integrity": meta.get("integrity") or "unknown",
        }
        web_entries.append(collect_web(dep, ns.evidence_dir, ns.cache))

    manifest = {
        "schema": MANIFEST_SCHEMA,
        "source_base": ns.source_base,
        "collection": (
            "One-time networked fetch of raw license evidence at each direct "
            "dependency's exact locked version (Go module zip from "
            "proxy.golang.org verified against frozen go.sum h1; npm tarball at "
            "lockfile resolved URL verified against lockfile integrity). "
            "Mechanical license-family file selection only; no legal or "
            "license-classification inference."
        ),
        "go": go_entries,
        "web": web_entries,
    }
    os.makedirs(ns.evidence_dir, exist_ok=True)
    with open(os.path.join(ns.evidence_dir, "manifest.json"), "w", encoding="utf-8") as fh:
        fh.write(jdump(manifest))
    real = sum(1 for e in go_entries + web_entries if e["fetch_status"] == "ok")
    print(json.dumps({"collected": real, "unknown": len(go_entries) + len(web_entries) - real}))
    return 0


# ------------------------------------------------------------------------ build


def cmd_build(ns) -> int:
    blobs = {k: git(ns.repo, ["show", f"{ns.source_base}:{v}"]) for k, v in FILES.items()}
    inputs = {k: sha256(v) for k, v in blobs.items()}

    gomod = blobs["go.mod"].decode("utf-8")
    gosum = blobs["go.sum"].decode("utf-8")
    pj = json.loads(blobs["package.json"].decode("utf-8"))
    lock = json.loads(blobs["package-lock.json"].decode("utf-8"))

    with open(os.path.join(ns.evidence_dir, "manifest.json"), encoding="utf-8") as fh:
        manifest = json.load(fh)
    if manifest.get("schema") != MANIFEST_SCHEMA:
        raise SystemExit("evidence manifest schema mismatch")
    go_ev = {f"{e['module']} {e['version']}": e for e in manifest.get("go", [])}
    web_ev = {e["name"]: e for e in manifest.get("web", [])}

    def raw_sha256(entry):
        """Re-hash the committed raw license file (integrity guard, no network)."""
        if entry.get("fetch_status") != "ok":
            return None
        path = os.path.join(ns.evidence_dir, entry["raw_file"])
        with open(path, "rb") as fh:
            data = fh.read()
        got = sha256(data)
        if got != entry["license_sha256"]:
            raise SystemExit(
                f"committed raw evidence hash mismatch for {entry['raw_file']}")
        return got

    locked = go_sum_locked_versions(gosum)
    go_deps = []
    for d in parse_go_direct(gomod):
        mod, ver = d["module"], d["version"]
        ev = go_ev.get(f"{mod} {ver}")
        if ev is None:
            ev = unknown_tuple("no evidence entry in committed manifest")
        else:
            raw_sha256(ev)
        go_deps.append({
            "module": mod,
            "version": ver,
            "go_sum_locked": f"{mod} {ver}" in locked,
            "upstream": mod,
            "license_file_path": ev["license_file_path"],
            "license_sha256": ev["license_sha256"],
            "evidence_url": ev["evidence_url"],
            "license_candidates": ev["license_candidates"],
            "artifact_verification": ev["artifact_verification"],
            "fetch_status": ev["fetch_status"],
        })

    lock_packages = lock.get("packages", {})
    web_deps = []
    for name in sorted(pj.get("dependencies", {})):
        meta = lock_packages.get(f"node_modules/{name}", {})
        ev = web_ev.get(name)
        if ev is None:
            ev = unknown_tuple("no evidence entry in committed manifest")
        else:
            raw_sha256(ev)
        web_deps.append({
            "name": name,
            "package_json_range": pj["dependencies"][name],
            "lock_version": meta.get("version", "unknown"),
            "license_metadata": meta.get("license") or "unknown",
            "resolved_url": meta.get("resolved") or "unknown",
            "lock_integrity": meta.get("integrity") or "unknown",
            "license_file_path": ev["license_file_path"],
            "license_sha256": ev["license_sha256"],
            "evidence_url": ev["evidence_url"],
            "license_candidates": ev["license_candidates"],
            "artifact_verification": ev["artifact_verification"],
            "fetch_status": ev["fetch_status"],
        })

    def full(evs):
        return sum(1 for e in evs if e["fetch_status"] == "ok")

    go_all_locked = all(d["go_sum_locked"] for d in go_deps) if go_deps else True
    web_all_locked = all(d["lock_version"] != "unknown" for d in web_deps)
    summary = {
        "source_base": ns.source_base,
        "inputs": {FILES[k]: inputs[k] for k in FILES},
        "go_direct_count": len(go_deps),
        "go_all_locked_in_sum": go_all_locked,
        "web_direct_count": len(web_deps),
        "web_all_locked": web_all_locked,
        "license_evidence_tuples": {
            "go_full_tuple": full(go_deps),
            "go_unknown_tuple": len(go_deps) - full(go_deps),
            "web_full_tuple": full(web_deps),
            "web_unknown_tuple": len(web_deps) - full(web_deps),
            "total_full_tuple": full(go_deps) + full(web_deps),
            "total_unknown_tuple": len(go_deps) + len(web_deps) - full(go_deps) - full(web_deps),
        },
        "note": "Direct dependencies only (package.json dependencies, not "
                "devDependencies; go.mod non-indirect requires). License "
                "evidence is a per-field tuple {license_file_path, "
                "license_sha256, evidence_url} fetched at the exact locked "
                "version (verified Go module zip / verified npm tarball); on "
                "failure each field is the literal 'unknown'. Raw lockfile "
                "license metadata is kept separately and never used as "
                "inference. No audit/upgrade/production NOTICE, no legal "
                "classification.",
    }

    os.makedirs(ns.out, exist_ok=True)
    artifacts = {
        "go_direct_deps.json": go_deps,
        "web_direct_deps.json": web_deps,
        "summary.json": summary,
    }
    hashes = {}
    for name, obj in artifacts.items():
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            fh.write(jdump(obj))
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    t = summary["license_evidence_tuples"]
    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-A10 receipt — Index direct-dependency NOTICE evidence

- **Issue:** <https://github.com/wcyws/xui/issues/283> · **Task:** `ZSB-A10` · **Batch:** #272
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Inputs (frozen source base)
""")
        for k in FILES:
            fh.write(f"- `{FILES[k]}` `{inputs[k]}`\n")
        fh.write(f"""
## License-evidence collection (per-field tuples, exact locked versions)
- Go module zips fetched from `proxy.golang.org` at the pinned version and
  verified against the frozen `go.sum` `h1:` dirhash before reading any file.
- Web tarballs fetched at the lockfile `resolved` URL and verified against the
  lockfile `integrity` (sha512) before reading any file.
- License file selected mechanically (alphabetically first license/copying/
  copyright/notice/patents file at the archive root). No legal or
  license-classification inference; on failure each field of
  {{license_file_path, license_sha256, evidence_url}} is the literal `unknown`.
- Full tuples: **{t['total_full_tuple']}** of {t['total_full_tuple'] + t['total_unknown_tuple']} rows;
  explicit-unknown rows: **{t['total_unknown_tuple']}**.

## Direct dependencies
- Go (non-indirect requires): **{len(go_deps)}** — all locked in `go.sum`: **{go_all_locked}**.
""")
        for d in go_deps:
            fh.write(f"  - `{d['module']} {d['version']}` go_sum_locked={d['go_sum_locked']}\n")
            fh.write(f"    license_file_path={d['license_file_path']} license_sha256={d['license_sha256']} evidence_url={d['evidence_url']}\n")
            fh.write(f"    fetch_status={d['fetch_status']} verification={json.dumps(d['artifact_verification'], sort_keys=True)}\n")
        fh.write(f"- Web (package.json dependencies): **{len(web_deps)}** — all resolved in lock: **{web_all_locked}**.\n")
        for d in web_deps:
            fh.write(f"  - `{d['name']}` lock `{d['lock_version']}` (range `{d['package_json_range']}`)\n")
            fh.write(f"    license_file_path={d['license_file_path']} license_sha256={d['license_sha256']} evidence_url={d['evidence_url']}\n")
            fh.write(f"    fetch_status={d['fetch_status']} verification={json.dumps(d['artifact_verification'], sort_keys=True)} lockfile_license_metadata={d['license_metadata']}\n")
        fh.write("""
## Artifacts
""")
        for n, h in hashes.items():
            fh.write(f"| {n} | `{h}` |\n")
        fh.write("""
## Minimum proof
- Direct dependencies only; versions read from / verified against lock files.
- Every row carries a license-evidence tuple; each field is real fetched
  evidence at the exact locked version or the literal `unknown` (per-field,
  never one generic unknown). No legal inference; no audit/upgrade/production
  NOTICE.
- `collect` runs once (networked) and commits raw evidence + manifest under
  `zcode_docs/artifacts/ZSB-A10/license_evidence/`; `build` is offline and
  deterministic. Repeated `build` does not alter source (frozen inputs only)
  and byte-identically regenerates artifacts.

```
ZCODE_STATUS state=codex-review issue=283 branch=zcode/ZSB-A10-dep-notice-evidence pr=332 head=<pending> blocked_by=none
```
""")
    print(json.dumps({
        "go": len(go_deps), "go_all_locked": go_all_locked,
        "web": len(web_deps), "web_all_locked": web_all_locked,
        "license_evidence_tuples": t,
    }))
    return 0


def go_sum_locked_versions(gosum: str):
    """Set of 'module version' that have an h1: hash line."""
    locked = set()
    for line in gosum.splitlines():
        parts = line.split()
        if len(parts) >= 3 and parts[2].startswith("h1:"):
            locked.add(f"{parts[0]} {parts[1]}")
    return locked


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    sub = ap.add_subparsers(dest="cmd", required=True)

    c = sub.add_parser("collect", help="one-time networked evidence fetch")
    c.add_argument("--repo", required=True)
    c.add_argument("--source-base", required=True)
    c.add_argument("--evidence-dir", required=True,
                   help="committed evidence dir (manifest.json + raw/)")
    c.add_argument("--cache", default=os.path.join(
        os.path.expanduser("~"), ".cache", "zsb-a10"),
        help="out-of-repo download cache")
    c.set_defaults(func=cmd_collect)

    b = sub.add_parser("build", help="offline deterministic artifact build")
    b.add_argument("--repo", required=True)
    b.add_argument("--source-base", required=True)
    b.add_argument("--evidence-dir", required=True)
    b.add_argument("--out", required=True)
    b.add_argument("--receipt", required=True)
    b.set_defaults(func=cmd_build)

    ns = ap.parse_args()
    return ns.func(ns)


if __name__ == "__main__":
    sys.exit(main())
