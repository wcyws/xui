# ZSB-B31 receipt - Markdown fenced-code inventory

- **Issue:** <https://github.com/wcyws/xui/issues/368> . **Task:** `ZSB-B31` . **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`

## Approach
A Markdown-aware scanner reads every fenced code block in `docs/**/*.md` from the
frozen source base. For each block it records source file, start/end line, fence
character and length, info string, language (first info token), verbatim line
count and the sha256 of the verbatim fenced content. Inline code spans are
counted separately so fenced vs inline code are clearly distinguished.

## Fence rules (CommonMark)
Opening fence: up to 3 leading spaces, 3+ backticks/tildes, optional info string.
Closing fence: up to 3 leading spaces, the same character >= opening length,
trailing whitespace only. A longer opening fence swallows shorter same-char
lines; an unterminated fence runs to EOF.

## Fixture self-test
`tools/ZSB-B31/fixtures/cases.md` proves ``` and ~~~ fences, language parsing
(first info token), empty-language blocks, a 4-backtick opening swallowing a
3-backtick line, an unterminated-to-EOF block, and inline-vs-fenced distinction.
- self-test pass: **True**

## Counts
- scanned markdown files: 138
- fenced code blocks: 197
- inline code spans: 12710
- by language: {'(none)': 1, 'bash': 5, 'go': 43, 'json': 2, 'sql': 5, 'text': 130, 'yaml': 11}
- by fence char: {'`': 197}
- unterminated fenced blocks: 0
- scanned-md-list sha256: `32e89938822b2bd25bbcd0455ab31ab1076db22f16c5826957fa82e78a49e630`

## Artifacts
| fenced.json | `3af2d4c5b11a360ee4aed50b1e55112f55a0092c95a6d11e93005a0f522c0917` |
| fenced.tsv | `f78609fa2b73ef4d23e733bd950376a6cf5befb6e1b721a804e0e16d71cd889a` |
| inline.json | `0752e81b417249db24f95ea553991f117e92163580fdbb00b9696b734f2ada90` |
| summary.json | `5235219e73b405ef37bbef22d0fa732eff7911c9ab6b895e4176b1199bb3ee38` |

## Minimum proof
- Two runs byte-identical (deterministic; no timestamps / absolute paths / env data).
- Fixtures prove fence parsing, language extraction and inline vs fenced distinction.
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=368 branch=zcode/ZSB-B31-markdown-fenced-code-inventory pr=<pending> head=<pending> blocked_by=none
```
