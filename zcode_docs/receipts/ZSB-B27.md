# ZSB-B27 receipt -- CSS selector and token index

- **Issue:** <https://github.com/wcyws/xui/issues/366> . **Task:** `ZSB-B27` . **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`

## Approach
Fixed-rule parse of tracked CSS (``src/styles.css``): comments stripped
(line breaks preserved), brace walker yields selectors / ``@keyframes`` /
at-rules. Each style-rule body yields custom-property definitions (``--x:``) and
``var(--x)`` uses; ``animation``/``animation-name`` identifiers matching a
``@keyframes`` name are keyframe references. Keyframe inner stops are recorded
under the keyframe, not as page selectors.

## Counts
- css files: 1
- selectors: 95 (by kind: {'class': 87, 'id': 1, 'pseudo': 1, 'type': 5, 'universal': 1})
- @keyframes: 1 (['spin']); stops: 1
- animation refs: 1
- custom-property defs: 12; uses: 81
- undefined var() uses: []
- at-rules: 0

## Input hashes
| src/styles.css | `884d93d3179e1461a88dae7412e2c106f216a13a35d939d01e2ae57aca825ee5` |

## Artifacts
| selectors.json | `b46d08c3ca0c8d8000f5f58f111110e8bafc6733b39749303f369f36d59b56a0` |
| keyframes.json | `a05911e87bf39053b07ad72630738d9c070edde28c2803fe0b780f3b04f5614e` |
| custom_properties.json | `e5f275b8e2a46246e84ea82b7510f3cb63bded429830f61791e405da72c8a082` |
| at_rules.json | `37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570` |
| summary.json | `3c3b79aca7fdc923fcb4afddef5d0cef805a3ff0075a473cfcfa29e245b9e0d6` |
| selectors.tsv | `b665c77fb5d46874f34378c0312d528a99baee356478fde7f3db377a6a88f679` |
| custom_properties.tsv | `76a8c7470fc6534b17cfbd4d4d7a2ec9ef5798954427d1de1fc97cb0486403f3` |

## Minimum proof
- Records selector/custom-property/keyframe definition+use with file/line/col.
- Parse rules fixed and documented; undefined var() uses explicit; no
  visual/design judgment.
- Source unchanged (read-only `git archive`); two runs byte-identical.

```
ZCODE_STATUS state=codex-review issue=366 branch=zcode/ZSB-B27-css-selector-token-index pr=<pending> head=<pending> blocked_by=none
```
