# ZSB-B28 receipt -- Web asset manifest

- **Issue:** <https://github.com/wcyws/xui/issues/364> . **Task:** `ZSB-B28` . **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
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
- web tracked files: 36
- assets: 1
- by format: {'svg': 1}
- with both dimensions: 1

## Input evidence
| web file list sha256 | `ab39c760f0990db625a3cdf125af9e4e0a0664e277f62c2bfb48926736577bec` |
| asset list sha256 | `357e0058396994b3c6e5cc31f79d167e9080c1dd5c9535918ba49fb980eb66b9` |

## Artifacts
| assets.json | `723d5922f787178607c69aeff50c5fb08e3046987022b0bf4845b74714b7a0a7` |
| assets.tsv | `579e11f4557160b9eca5d82e6fdcf1da91ea02d6636d126c8f1832bfbfc3e91c` |
| summary.json | `cf1febfee3a21e904f98c6246c00211ad0d50bd29efd1060a4ba40efe64305ad` |

## Minimum proof
- Records format/dimensions/size/sha256 per asset; unknown dims explicit.
- No asset copied or edited; source unchanged; two runs byte-identical.

```
ZCODE_STATUS state=codex-review issue=364 branch=zcode/ZSB-B28-web-asset-manifest pr=<pending> head=<pending> blocked_by=none
```
