# ZSB-B35 receipt — Markdown image and local-asset index

- **Issue:** <https://github.com/wcyws/xui/issues/375> · **Task:** `ZSB-B35` · **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Approach
Markdown image constructs (inline, full-reference, collapsed) in `docs/**/*.md`
are mapped to resolved repo paths; existing tracked blobs get sha256 + pixel
dimensions (PNG/JPEG/GIF/WebP/BMP; SVG vector -> null). All repo-tracked image
assets are indexed. Fenced/inline code is skipped; missing targets are reported
only.

## Fixture self-test
`tools/ZSB-B35/fixtures/cases.md` + self-test prove the rules.
- present_match (extracted == expected): **True**
- forbidden_clean (no fenced/inline false images): **True**
- png_dims reader (1x1 png -> w=1,h=1,png): **True**
- svg format detected: **svg**

## Counts
- scanned markdown files: 138
- image references: 0
- tracked image assets: 1
- by kind: {}
- missing targets: 0

## Artifacts
| images.json | `37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570` |
| assets.json | `814cf620fc5d068470c642101f6090747a4242e04809b9a2b1439f86d21dc4f8` |
| missing.json | `37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570` |
| summary.json | `0d42193f3c5698ba4a59d4f96f143526ebf4d6226978f4db1769e938238e4336` |
| images.tsv | `9344796f1eaa674a78d1651687385fe9ca62aafdbb75d9242cbc3e0d6b35e7fc` |

## Minimum proof
- Two runs byte-identical.
- Fixtures prove fenced/inline code exclusions and the dimension reader.
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=375 branch=zcode/ZSB-B35-md-image-asset-index pr=<pending> head=<pending> blocked_by=none
```
