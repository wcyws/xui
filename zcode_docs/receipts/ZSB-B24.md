# ZSB-B24 receipt -- Frontend test inventory

- **Issue:** <https://github.com/wcyws/xui/issues/361> . **Task:** `ZSB-B24` . **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`

## Approach
Tracked files under ``web/`` are classified as test files by suffix
(``.test``/``.spec`` variants), ``__tests__/`` directory, or top-level
``test/``/``tests/`` dir. Each test file is parsed with fixed rules for the
framework call API (``describe``/``it``/``test`` and ``.skip``/``.only``/``.todo``
variants, plus f/x prefixes). The first argument is captured as the name when it
is a static string literal; otherwise it is marked ``dynamic``. Framework is
inferred from vitest/jest/@testing-library/node:test imports.

## Counts
- web tracked files scanned: 36
- test files: 0
- suites: 0
- tests: 0
- dynamic names: 0

## Fixture self-test
`tools/ZSB-B24/fixtures/sample.test.ts` proves the parser rules.
- tests_match: **True**
- suites_match: **True**
- self-test pass: **True**

## Input evidence
| web file list sha256 | `ab39c760f0990db625a3cdf125af9e4e0a0664e277f62c2bfb48926736577bec` |
| web test-file list sha256 | `01ba4719c80b6fe911b091a7c05124b64eeece964e09c058ef8f9805daca546b` |

## Artifacts
| tests.json | `37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570` |
| suites.json | `37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570` |
| files.json | `37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570` |
| files.tsv | `6128dc57b3374f7fa7691ad5fb59af9241605f7668e6e19db3f53640980d8fc2` |
| tests.tsv | `fe56d12ee245c814173dfa7fb297590f9e1856b21ee3366c2a77cc8785495643` |
| summary.json | `e92563af01dfeb5df73e52cfd65e1bf4a1ef9f4f5eb6bb325de4ed76d45afc47` |

## Minimum proof
- Records framework call / name / file / line; dynamic names marked dynamic.
- Empty inventory is genuine (no test files under web/ at the frozen base),
  proven by the fixture self-test which exercises the same parser.
- No coverage or browser tests run; source unchanged; two runs byte-identical.

```
ZCODE_STATUS state=codex-review issue=361 branch=zcode/ZSB-B24-frontend-test-inventory pr=<pending> head=<pending> blocked_by=none
```
