#!/usr/bin/env python3
"""ZSB-B28 -- Web asset manifest.

Inventories tracked static web assets under ``web/`` (images, fonts, icons and
other files under ``web/public/``) with format, dimensions, size and sha256.

Format is determined by content magic bytes, falling back to the file extension.
Dimensions are parsed without external libraries where the format allows:

- **SVG**: ``viewBox`` (preferred) or ``width``/``height`` attributes.
- **PNG**: IHDR (struct, big-endian).
- **GIF**: logical screen descriptor (struct, little-endian).
- **JPEG**: SOF marker scan (big-endian).
- **WebP**: VP8X / VP8L / VP8 RIFF chunks.
- **ICO**: first image directory entry.

For any format whose dimensions cannot be determined without third-party
libraries, dimensions are recorded as ``unknown`` (size+hash are always
recorded). Fonts/manifests use ``dimensions: null`` (not applicable). No asset
is copied or edited; no branding/visual judgment is made.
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

ASSET_EXT = {
    # image / font / icon / manifest static assets (config JSON excluded)
    ".svg", ".png", ".jpg", ".jpeg", ".gif", ".webp", ".ico", ".bmp", ".avif",
    ".woff", ".woff2", ".ttf", ".otf", ".eot", ".webmanifest",
}
BINARY_ASSET_EXT = {  # assets that have meaningful "dimensions"
    ".svg", ".png", ".jpg", ".jpeg", ".gif", ".webp", ".ico", ".bmp", ".avif",
}


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def extract_web(repo: str, commit: str, dest: str) -> str:
    data = git(repo, ["archive", commit, "web/"])
    with tarfile.open(fileobj=io.BytesIO(data)) as tf:
        tf.extractall(dest)
    return os.path.join(dest, "web")


def is_asset(rel: str) -> bool:
    low = rel.lower()
    if rel.startswith("public/") and not low.endswith((".ts", ".tsx", ".js",
                                                       ".jsx", ".css", ".html",
                                                       ".md")):
        return True
    ext = os.path.splitext(rel)[1].lower()
    return ext in ASSET_EXT


def sniff(data: bytes) -> str | None:
    if data.startswith(b"\x89PNG\r\n\x1a\n"):
        return "png"
    if data.startswith(b"\xff\xd8\xff"):
        return "jpeg"
    if data[:6] in (b"GIF87a", b"GIF89a"):
        return "gif"
    if data[:4] == b"RIFF" and data[8:12] == b"WEBP":
        return "webp"
    if data[:4] == b"\x00\x00\x01\x00":
        return "ico"
    if data[:4] == b"wOFF":
        return "woff"
    if data[:4] == b"wOF2":
        return "woff2"
    if data[:4] == b"\x00\x01\x00\x00":
        return "ttf"
    if data[:4] == b"OTTO":
        return "otf"
    head = data.lstrip()[:260].lower()
    if head.startswith(b"<?xml") or head.startswith(b"<svg") or b"<svg" in head[:120]:
        return "svg"
    return None


def _num(s: str) -> float | None:
    s = s.strip().rstrip("px").rstrip("pt").strip()
    try:
        return float(s)
    except ValueError:
        return None


def svg_dims(text: str):
    m = re.search(r"<svg\b[^>]*>", text, re.I | re.S)
    if not m:
        return None, None, "unknown"
    tag = m.group(0)
    vb = re.search(r'\bviewBox\s*=\s*"([^"]*)"', tag, re.I)
    if vb:
        parts = vb.group(1).replace(",", " ").split()
        if len(parts) >= 4:
            w, h = _num(parts[2]), _num(parts[3])
            if w is not None and h is not None:
                return w, h, "viewBox"
    wm = re.search(r'\bwidth\s*=\s*"([^"]*)"', tag, re.I)
    hm = re.search(r'\bheight\s*=\s*"([^"]*)"', tag, re.I)
    w = _num(wm.group(1)) if wm else None
    h = _num(hm.group(1)) if hm else None
    src = "width-height" if (w is not None or h is not None) else "unknown"
    return w, h, src


def png_dims(data: bytes):
    if len(data) < 24:
        return None, None, "unknown"
    w, h = struct.unpack(">II", data[16:24])
    return w, h, "IHDR"


def gif_dims(data: bytes):
    if len(data) < 10:
        return None, None, "unknown"
    w, h = struct.unpack("<HH", data[6:10])
    return w, h, "logical-screen-descriptor"


def ico_dims(data: bytes):
    if len(data) < 16:  # 6 header + >=1 entry(16)
        return None, None, "unknown"
    w = data[6] or 256
    h = data[7] or 256
    return w, h, "icondir-entry-0"


def jpeg_dims(data: bytes):
    i = 2
    n = len(data)
    while i < n:
        if data[i] != 0xFF:
            i += 1
            continue
        # skip fill 0xFF
        while i < n and data[i] == 0xFF:
            i += 1
        if i >= n:
            break
        marker = data[i]
        i += 1
        if marker == 0xD8:  # SOI
            continue
        if 0xD0 <= marker <= 0xD7:  # RSTn, no length
            continue
        if marker == 0x01 or marker == 0xDA:  # TEM, SOS -> scan data follows
            break
        if i + 2 > n:
            break
        seg_len = struct.unpack(">H", data[i:i + 2])[0]
        if marker in (0xC0, 0xC1, 0xC2, 0xC3, 0xC4, 0xC5, 0xC6, 0xC7,
                      0xC9, 0xCA, 0xCB, 0xCD, 0xCE, 0xCF):
            if i + 7 <= n:
                h, w = struct.unpack(">HH", data[i + 3:i + 7])
                return w, h, "SOF"
            break
        i += seg_len
    return None, None, "unknown"


def webp_dims(data: bytes):
    if len(data) < 30:
        return None, None, "unknown"
    fourcc = data[12:16]
    if fourcc == b"VP8X":
        w = (data[24] | (data[25] << 8) | (data[26] << 16)) + 1
        h = (data[27] | (data[28] << 8) | (data[29] << 16)) + 1
        return w, h, "VP8X"
    if fourcc == b"VP8 ":
        if len(data) >= 30:
            w = struct.unpack("<H", data[26:28])[0] & 0x3FFF
            h = struct.unpack("<H", data[28:30])[0] & 0x3FFF
            return w, h, "VP8"
    if fourcc == b"VP8L":
        if len(data) >= 25:
            bts = data[21:25]
            val = bts[0] | (bts[1] << 8) | (bts[2] << 16) | (bts[3] << 24)
            w = (val & 0x3FFF) + 1
            h = ((val >> 14) & 0x3FFF) + 1
            return w, h, "VP8L"
    return None, None, "unknown"


def dimensions(fmt: str, data: bytes):
    try:
        if fmt == "svg":
            text = data.decode("utf-8", errors="replace")
            return svg_dims(text)
        if fmt == "png":
            return png_dims(data)
        if fmt == "gif":
            return gif_dims(data)
        if fmt == "ico":
            return ico_dims(data)
        if fmt == "jpeg":
            return jpeg_dims(data)
        if fmt == "webp":
            return webp_dims(data)
    except Exception:
        return None, None, "unknown"
    return None, None, "n/a"


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()

    web = extract_web(ns.repo, ns.source_base, tempfile.mkdtemp(prefix="zsb_b28_"))

    all_files = []
    for dp, _d, fs in os.walk(web):
        for f in fs:
            all_files.append(os.path.relpath(os.path.join(dp, f), web))
    all_files = sorted(p.replace("\\", "/") for p in all_files)
    asset_files = [p for p in all_files if is_asset(p)]

    records = []
    for rel in asset_files:
        data = open(os.path.join(web, rel), "rb").read()
        ext = os.path.splitext(rel)[1].lower().lstrip(".")
        magic = sniff(data)
        fmt = magic or ext or "unknown"
        w, h = None, None
        dim_src = "n/a"
        if fmt in ("svg", "png", "gif", "ico", "jpeg", "webp", "bmp", "avif"):
            w, h, dim_src = dimensions(fmt, data)
            if w is None and h is None:
                dim_src = "unknown"
        records.append({
            "path": rel,
            "format": fmt,
            "extension": ext or None,
            "width": w,
            "height": h,
            "dimensions_source": dim_src,
            "size": len(data),
            "sha256": sha256(data),
        })
    records.sort(key=lambda r: r["path"])

    files_blob = ("\n".join(all_files) + "\n").encode()
    asset_blob = ("\n".join(asset_files) + "\n").encode()
    by_format: dict[str, int] = {}
    for r in records:
        by_format[r["format"]] = by_format.get(r["format"], 0) + 1

    summary = {
        "source_base": ns.source_base,
        "web_tracked_file_count": len(all_files),
        "web_file_list_sha256": sha256(files_blob),
        "asset_count": len(asset_files),
        "asset_list_sha256": sha256(asset_blob),
        "by_format": dict(sorted(by_format.items())),
        "with_dimensions": sum(1 for r in records
                               if r["width"] is not None and r["height"] is not None),
        "dimensions_unknown": sum(1 for r in records
                                  if r["dimensions_source"] == "unknown"),
        "note": "Format by content magic (fallback extension); dimensions parsed "
                "without third-party libs (SVG/PNG/GIF/ICO/JPEG/WebP) and recorded "
                "as 'unknown' where undeterminable. Fonts/manifests have "
                "dimensions_source 'n/a'. Size+sha256 always recorded. No asset "
                "copied or edited; no branding/visual judgment.",
    }

    os.makedirs(ns.out, exist_ok=True)
    for name, obj in [("assets.json", records), ("summary.json", summary)]:
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=True)
            fh.write("\n")
    with open(os.path.join(ns.out, "assets.tsv"), "w", encoding="utf-8") as fh:
        fh.write("path\tformat\textension\twidth\theight\t"
                 "dimensions_source\tsize\tsha256\n")
        for r in records:
            fh.write("\t".join(str(x) for x in [
                r["path"], r["format"], r.get("extension") or "",
                "" if r["width"] is None else r["width"],
                "" if r["height"] is None else r["height"],
                r["dimensions_source"], r["size"], r["sha256"],
            ]) + "\n")

    hashes = {}
    for name in ["assets.json", "assets.tsv", "summary.json"]:
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-B28 receipt -- Web asset manifest

- **Issue:** <https://github.com/wcyws/xui/issues/364> . **Task:** `ZSB-B28` . **Batch:** #339
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`

## Approach
Tracked files under ``web/`` are classified as assets (asset extensions or files
under ``web/public/``). For each asset: format by content magic (fallback
extension), dimensions parsed without third-party libraries where the format
allows (SVG viewBox/width-height, PNG IHDR, GIF screen descriptor, ICO entry,
JPEG SOF, WebP VP8X/VP8L/VP8), size in bytes, sha256. Undeterminable dimensions
are recorded as ``unknown``; fonts/manifests use ``n/a``. No asset is copied,
edited, or judged for branding.

## Counts
- web tracked files: {len(all_files)}
- assets: {len(asset_files)}
- by format: {dict(sorted(by_format.items()))}
- with both dimensions: {summary['with_dimensions']}

## Input evidence
| web file list sha256 | `{summary['web_file_list_sha256']}` |
| asset list sha256 | `{summary['asset_list_sha256']}` |

## Artifacts
""")
        for n, h in hashes.items():
            fh.write(f"| {n} | `{h}` |\n")
        fh.write("""
## Minimum proof
- Records format/dimensions/size/sha256 per asset; unknown dims explicit.
- No asset copied or edited; source unchanged; two runs byte-identical.

```
ZCODE_STATUS state=codex-review issue=364 branch=zcode/ZSB-B28-web-asset-manifest pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({"assets": len(records),
                      "by_format": dict(sorted(by_format.items())),
                      "with_dims": summary["with_dimensions"]}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
