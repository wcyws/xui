# ZSB-B12 receipt — Go Test/Benchmark/Fuzz/Example inventory

- **Issue:** <https://github.com/wcyws/xui/issues/351> · **Task:** `ZSB-B12` · **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Deliverable

`tools/ZSB-B12/main.go` (+ `go.mod`, `README.md`) — inventories Go test-suite
functions in tracked `*_test.go` files at the frozen source-base commit.

Output columns (`artifacts/ZSB-B12/test_inventory.csv`): `kind,name,file,line`.

Classification uses the `go test` name-prefix rule (`go help testfunc`): a
package-level function (no receiver) whose name has prefix `Test` / `Benchmark`
/ `Fuzz` / `Example` followed by end-of-name or a non-lowercase letter. Every
match is emitted verbatim — duplicates and dynamic facts preserved, nothing
executed (no fuzz, no coverage).

## Input

- Tracked `*_test.go` files enumerated by
  `git -C <repo> ls-tree -r --name-only f6f51dc` filtered to `*_test.go`.
- Content read via `git cat-file blob f6f51dc:<path>` — working tree never read.

## Determinism / cwd-independence proof

Binary built once (`go build`), then run from two unrelated cwds:

| cwd | test files | rows | `test_inventory.csv` sha-256 |
|---|---|---|---|
| `/tmp` | 68 | 408 | `7226d6f5c99c8c853ad573509e703170308a5173ca37e26fa5bb967aa68a77aa` |
| `/root` | 68 | 408 | `7226d6f5c99c8c853ad573509e703170308a5173ca37e26fa5bb967aa68a77aa` |

`diff -r` of the two output directories: identical. No timestamps, absolute
paths, or environment data in any artifact.

## Artifacts

| file | sha-256 |
|---|---|
| `artifacts/ZSB-B12/test_inventory.csv` | `7226d6f5c99c8c853ad573509e703170308a5173ca37e26fa5bb967aa68a77aa` |
| `artifacts/ZSB-B12/run_report.json` | `c29f2eacedbdcfe9c7a47a5ae746df079e1ab3c1ca7f9c27b38cb91b18ea48e7` |

## Minimum proof

- 68 tracked `*_test.go` files scanned; 408 rows classified —
  Test=398, Example=10, Benchmark=0, Fuzz=0 (run_report.json).
- CSV parses: header + 408 four-column data rows; zero parse errors.
- Two cwd runs byte-identical (sha-256 above).
- Path allowlist satisfied: writes only under
  `zcode_docs/{tools,artifacts}/ZSB-B12/**` and this receipt.
- `git diff --check`: clean (no whitespace errors).

## Permanent exclusions honored

No modification of `main`, `docs/**`, product code, migrations, dependencies,
workflows, Codex/PM branches, or another task directory. No execution of tests,
fuzz, or coverage. No architecture/ownership/schema/contract/readiness/
completion/security/compliance/legal/coverage/priority conclusions.

```
ZCODE_STATUS state=codex-review issue=351 branch=zcode/ZSB-B12-test-bench-fuzz-example-inventory pr=<pending> head=<pending> blocked_by=none
```
