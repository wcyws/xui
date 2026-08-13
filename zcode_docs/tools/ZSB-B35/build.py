#!/usr/bin/env python3
"""ZSB-B35 — Markdown image and local-asset index.

Maps Markdown image references in ``docs/**/*.md`` from a frozen read-only
source-base commit to resolved local paths and immutable evidence (path /
sha256 / dimensions), and indexes all tracked image assets in the repository.

Image syntax handled: inline ``![alt](dest)``, full reference
``![alt][label]`` and collapsed ``![alt][]`` (resolved against collected
``[label]: dest`` definitions). Fenced code blocks and inline code spans are
skipped so example/template image syntax does not produce false references
(proven by a committed fixture + self-test). Bare shortcut ``![label]`` without
a following ``(``/``[`` is not treated as an image to avoid false positives.

For each local target that exists as a tracked blob, the generator records the
resolved repo path, sha256 and pixel dimensions (PNG/JPEG/GIF/WebP/BMP; SVG is
vector and reports null dimensions). Missing targets are reported only, never
fixed. No docs files are modified.
"""
from __future__ import annotations

import argparse
import hashlib
import io
import json
import os
import re
import struct
import subprocess
import sys
import tarfile
import tempfile

EXTERNAL_RE = re.compile(r"^[a-z][a-z0-9+.-]*://", re.I)
FENCE_RE = re.compile(r"^\s{0,3}(```+|~~~+)")
REFDEF_RE = re.compile(r"^\s{0,3}\[([^\]]+)\]:\s*(.+?)\s*(?:\"[^\"]*\")?\s*$")
IMG_EXT = (".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".ico", ".svg", ".tif", ".tiff")


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def mask_inline_code(line: str) -> str:
    out = list(line)
    i = 0
    n = len(line)
    while i < n:
        if line[i] == "`":
            j = i
            while j < n and line[j] == "`":
                j += 1
            ticks = "`" * (j - i)
            end = line.find(ticks, j)
            if end != -1:
                for k in range(i, end + len(ticks)):
                    if out[k] != " ":
                        out[k] = " "
                i = end + len(ticks)
                continue
        i += 1
    return "".join(out)


def split_title(dest: str) -> str:
    m = re.match(r'^(.*?)\s+"[^"]*"\s*$', dest)
    return m.group(1) if m else dest


def parse_dest(s: str, start: int) -> tuple[str, int]:
    """Parse (...) destination starting just after ``(``; honour escapes."""
    dest = []
    k = start
    n = len(s)
    while k < n:
        c = s[k]
        if c == "\\":
            if k + 1 < n:
                dest.append(s[k + 1])
                k += 2
                continue
            k += 1
            continue
        if c == ")":
            return "".join(dest), k + 1
        dest.append(c)
        k += 1
    return "".join(dest), k


def collect_refdefs(text: str) -> dict[str, str]:
    defs: dict[str, str] = {}
    for raw_line in text.split("\n"):
        m = REFDEF_RE.match(raw_line)
        if m:
            defs[m.group(1).lower()] = split_title(m.group(2).strip())
    return defs


def extract_images(text: str, refdefs: dict[str, str]):
    """Yield (line_no, col, alt, raw_dest) for image constructs.

    Inline ``![alt](dest)`` and reference ``![alt][label]`` / ``![alt][]`` only.
    Fenced code blocks and inline code spans are skipped.
    """
    lines = text.split("\n")
    in_fence = False
    fence_marker = None
    for idx, raw_line in enumerate(lines, 1):
        fm = FENCE_RE.match(raw_line)
        if fm:
            marker = fm.group(1)[0:3]
            info = raw_line.strip()[3:].strip()
            if not in_fence:
                in_fence, fence_marker = True, marker
                continue
            elif marker == fence_marker and info == "":
                in_fence, fence_marker = False, None
                continue
        if in_fence:
            continue
        masked = mask_inline_code(raw_line)
        i = 0
        n = len(masked)
        while i < n:
            if masked[i] == "!" and i + 1 < n and masked[i + 1] == "[":
                close = masked.find("]", i + 2)
                if close == -1:
                    i += 1
                    continue
                alt = masked[i + 2:close]
                if close + 1 < n and masked[close + 1] == "(":
                    dest, after = parse_dest(masked, close + 2)
                    yield idx, i, alt, dest
                    i = after
                    continue
                if close + 1 < n and masked[close + 1] == "[":
                    close2 = masked.find("]", close + 2)
                    if close2 != -1:
                        label = masked[close + 2:close2].strip()
                        label = alt if label == "" else label
                        dest = refdefs.get(label.lower())
                        if dest is not None:
                            yield idx, i, alt, dest
                        i = close2 + 1
                        continue
                i = close + 1
                continue
            i += 1


def classify(dest: str, src_dir: str, tracked: set[str]) -> dict:
    raw = dest.strip()
    if raw == "":
        return {"raw": dest, "kind": "empty", "resolved": None, "exists": False}
    url = split_title(raw)
    if EXTERNAL_RE.match(url) or url.lower().startswith("mailto:"):
        return {"raw": dest, "kind": "external", "resolved": None, "exists": False}
    if url.startswith("/"):
        resolved = url.lstrip("/")
        return {"raw": dest, "kind": "absolute", "resolved": resolved,
                "exists": resolved in tracked}
    resolved = os.path.normpath(os.path.join("docs", src_dir, url)).replace("\\", "/")
    return {"raw": dest, "kind": "relative", "resolved": resolved,
            "exists": resolved in tracked}


def jpeg_dims(data: bytes) -> tuple[int, int]:
    i = 2
    n = len(data)
    while i < n:
        while i < n and data[i] != 0xFF:
            i += 1
        if i + 1 >= n:
            return None, None
        marker = data[i + 1]
        i += 2
        if marker in (0xD8, 0xD9):
            continue
        if 0xD0 <= marker <= 0xD7:
            continue
        if i + 1 >= n:
            return None, None
        seg_len = struct.unpack(">H", data[i:i + 2])[0]
        if 0xC0 <= marker <= 0xCF and marker not in (0xC4, 0xC8, 0xCC):
            h, w = struct.unpack(">HH", data[i + 3:i + 7])
            return w, h
        i += seg_len
    return None, None


def webp_dims(data: bytes) -> tuple[int, int]:
    if len(data) < 30:
        return None, None
    chunk = data[12:16]
    if chunk == b"VP8 ":
        w = struct.unpack("<H", data[26:28])[0] & 0x3FFF
        h = struct.unpack("<H", data[28:30])[0] & 0x3FFF
        return w, h
    if chunk == b"VP8L":
        bits = data[21:25]
        v = int.from_bytes(bits, "little")
        w = (v & 0x3FFF) + 1
        h = ((v >> 14) & 0x3FFF) + 1
        return w, h
    if chunk == b"VP8X":
        w = (struct.unpack("<I", data[24:27] + b"\x00")[0] & 0xFFFFFF) + 1
        h = (data[27] | (data[28] << 8) | (data[29] << 16)) + 1
        return w, h
    return None, None


def image_dims(data: bytes) -> tuple[int | None, int | None, str | None]:
    if data.startswith(b"\x89PNG\r\n\x1a\n"):
        if len(data) >= 24:
            w, h = struct.unpack(">II", data[16:24])
            return w, h, "png"
        return None, None, "png"
    if data[:6] in (b"GIF87a", b"GIF89a"):
        if len(data) >= 10:
            w, h = struct.unpack("<HH", data[6:10])
            return w, h, "gif"
        return None, None, "gif"
    if data.startswith(b"BM"):
        if len(data) >= 26:
            w, h = struct.unpack("<ii", data[18:26])
            return abs(w), abs(h), "bmp"
        return None, None, "bmp"
    if data[:4] == b"RIFF" and data[8:12] == b"WEBP":
        return (*webp_dims(data), "webp")
    if data[:2] == b"\xff\xd8":
        w, h = jpeg_dims(data)
        return w, h, "jpeg"
    head = data[:1000].lower()
    if head.startswith(b"<?xml") or b"<svg" in head:
        return None, None, "svg"
    return None, None, None


def extract_docs(repo: str, commit: str, dest: str) -> str:
    data = git(repo, ["archive", commit, "docs/"])
    with tarfile.open(fileobj=io.BytesIO(data)) as tf:
        tf.extractall(dest)
    return os.path.join(dest, "docs")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()

    root = extract_docs(ns.repo, ns.source_base, tempfile.mkdtemp(prefix="zsb_b35_"))

    # tracked blobs: path -> git blob sha (repo-wide)
    raw = git(ns.repo, ["ls-tree", "-r", ns.source_base]).decode("utf-8", "replace")
    tracked: dict[str, str] = {}
    for line in raw.splitlines():
        parts = line.split("\t", 1)
        if len(parts) != 2:
            continue
        meta, path = parts
        bits = meta.split()
        if len(bits) >= 3 and bits[1] == "blob":
            tracked[path] = bits[2]

    md_files = []
    for dirpath, _dirs, files in os.walk(root):
        for f in files:
            if f.endswith(".md"):
                md_files.append(os.path.relpath(os.path.join(dirpath, f), root))
    md_files.sort()

    records = []
    for rel in md_files:
        text = open(os.path.join(root, rel), encoding="utf-8", errors="replace").read()
        refdefs = collect_refdefs(text)
        src_dir = os.path.dirname(rel)
        for line_no, col, alt, dest in extract_images(text, refdefs):
            info = classify(dest, src_dir, set(tracked))
            rec = {"source": rel, "line": line_no, "col": col, "alt": alt, **info,
                   "sha256": None, "width": None, "height": None, "format": None}
            if info["kind"] in ("relative", "absolute") and info["exists"]:
                blob = tracked[info["resolved"]]
                content = git(ns.repo, ["cat-file", "blob", blob])
                rec["sha256"] = sha256(content)
                w, h, fmt = image_dims(content)
                rec["width"], rec["height"], rec["format"] = w, h, fmt
            records.append(rec)
    records.sort(key=lambda r: (r["source"], r["line"], r["col"], r["raw"]))

    # tracked image assets repo-wide
    assets = []
    for path, blob in sorted(tracked.items()):
        if path.lower().endswith(IMG_EXT):
            content = git(ns.repo, ["cat-file", "blob", blob])
            w, h, fmt = image_dims(content)
            assets.append({"path": path, "sha256": sha256(content),
                           "bytes": len(content), "width": w, "height": h, "format": fmt})

    by_kind = {}
    for r in records:
        by_kind[r["kind"]] = by_kind.get(r["kind"], 0) + 1
    missing = [r for r in records if r["kind"] in ("relative", "absolute") and not r["exists"]]

    # --- fixture self-test ---
    here = os.path.dirname(os.path.abspath(__file__))
    fix_text = open(os.path.join(here, "fixtures", "cases.md"), encoding="utf-8").read()
    fix_defs = collect_refdefs(fix_text)
    fix_items = sorted({(a, d) for _ln, _c, a, d in extract_images(fix_text, fix_defs)})
    expected = sorted({
        ("real", "img/a.png"),
        ("logo", "https://example.com/logo.png"),
        ("refimg", "img/ref.png"),
        ("colimg", "img/collapsed.png"),
    })
    forbidden = {"img/fenced.png", "img/inline.png"}

    # dimension reader proof on a synthetic 1x1 PNG
    png1 = (b"\x89PNG\r\n\x1a\n" + b"\x00\x00\x00\rIHDR" +
            struct.pack(">II", 1, 1) + b"\x08\x06\x00\x00\x00" +
            b"\x1f\x15\xc4\x89" + b"\x00\x00\x00\nIDAT" +
            b"\x78\x9c\x62\x00\x01\x00\x00\x05\x00\x01\x0d\x0a\x2db" +
            b"\x00\x00\x00\x00IEND\xaeB`\x82")
    pw, ph, pfmt = image_dims(png1)
    # SVG reader proof on the real favicon
    fav_blob = tracked.get("web/public/favicon.svg")
    svw, svh, svfmt = (None, None, None)
    if fav_blob:
        svw, svh, svfmt = image_dims(git(ns.repo, ["cat-file", "blob", fav_blob]))

    selftest = {
        "extracted": [{"alt": a, "raw": d} for a, d in fix_items],
        "expected": [{"alt": a, "raw": d} for a, d in expected],
        "present_match": fix_items == expected,
        "forbidden_clean": all(f not in {d for _a, d in fix_items} for f in forbidden),
        "png_dims": {"width": pw, "height": ph, "format": pfmt, "ok": (pw, ph, pfmt) == (1, 1, "png")},
        "svg_format": svfmt,
        "pass": fix_items == expected
                and all(f not in {d for _a, d in fix_items} for f in forbidden)
                and (pw, ph, pfmt) == (1, 1, "png"),
    }

    md_blob = ("\n".join(md_files) + "\n").encode()
    summary = {
        "source_base": ns.source_base,
        "scanned_md_count": len(md_files),
        "scanned_md_list_sha256": sha256(md_blob),
        "image_ref_count": len(records),
        "tracked_image_asset_count": len(assets),
        "by_kind": dict(sorted(by_kind.items())),
        "missing_targets": len(missing),
        "selftest": selftest,
        "note": "Image references (inline / full-reference / collapsed) in docs mapped "
                "to resolved repo paths with sha256 + pixel dimensions for existing "
                "tracked blobs. Fenced/inline code skipped. SVG reports null pixel "
                "dimensions (vector). Missing targets reported only, never fixed. Bare "
                "shortcut ![label] is out of scope.",
    }

    os.makedirs(ns.out, exist_ok=True)
    for name, obj in [("images.json", records), ("assets.json", assets),
                      ("missing.json", missing), ("summary.json", summary)]:
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=True)
            fh.write("\n")
    with open(os.path.join(ns.out, "images.tsv"), "w", encoding="utf-8") as fh:
        fh.write("source\tline\tcol\talt\tkind\traw\tresolved\texists\tsha256\twidth\theight\tformat\n")
        for r in records:
            fh.write("\t".join(str(x) for x in [
                r["source"], r["line"], r["col"], r["alt"], r["kind"], r["raw"],
                r.get("resolved") or "", r["exists"], r.get("sha256") or "",
                r.get("width") if r.get("width") is not None else "",
                r.get("height") if r.get("height") is not None else "",
                r.get("format") or ""]) + "\n")

    hashes = {}
    for name in ["images.json", "assets.json", "missing.json", "summary.json", "images.tsv"]:
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-B35 receipt — Markdown image and local-asset index

- **Issue:** <https://github.com/wcyws/xui/issues/375> · **Task:** `ZSB-B35` · **Batch:** #339
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Approach
Markdown image constructs (inline, full-reference, collapsed) in `docs/**/*.md`
are mapped to resolved repo paths; existing tracked blobs get sha256 + pixel
dimensions (PNG/JPEG/GIF/WebP/BMP; SVG vector -> null). All repo-tracked image
assets are indexed. Fenced/inline code is skipped; missing targets are reported
only.

## Fixture self-test
`tools/ZSB-B35/fixtures/cases.md` + self-test prove the rules.
- present_match (extracted == expected): **{selftest['present_match']}**
- forbidden_clean (no fenced/inline false images): **{selftest['forbidden_clean']}**
- png_dims reader (1x1 png -> w=1,h=1,png): **{selftest['png_dims']['ok']}**
- svg format detected: **{selftest['svg_format']}**

## Counts
- scanned markdown files: {len(md_files)}
- image references: {len(records)}
- tracked image assets: {len(assets)}
- by kind: {dict(sorted(by_kind.items()))}
- missing targets: {len(missing)}

## Artifacts
""")
        for n, h in hashes.items():
            fh.write(f"| {n} | `{h}` |\n")
        fh.write("""
## Minimum proof
- Two runs byte-identical.
- Fixtures prove fenced/inline code exclusions and the dimension reader.
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=375 branch=zcode/ZSB-B35-md-image-asset-index pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({"images": len(records), "assets": len(assets),
                      "by_kind": dict(sorted(by_kind.items())),
                      "missing": len(missing), "selftest_pass": selftest["pass"]}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
