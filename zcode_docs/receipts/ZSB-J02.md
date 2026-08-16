# ZSB-J02 receipt — Go type dependency evidence neighborhood

Issue #567 ([Zcode Sidecar][ZSB-J02]); branch `zcode/ZSB-J02-type-neighborhood`.
Navigation-only join of the accepted exact Go named-type dependency graph
(ZSB-E02) onto the ZSB-I02 declaration dossier spine. No layering,
ownership, compatibility, cycle or API judgment; no transitive closure; no
interface-satisfaction inference; roles and sites preserved verbatim.

## Bases

| role | commit |
| ---- | ------ |
| mailbox/input base (inputs read as git blobs) | `f1bb635d31e3da06173821511014686e59c4bbea` |
| read-only product source base (source checks) | `64499dfa7abd49c73d9ecd6303c161071d4614cb` |
| E02 producer source base | `772d0bb93401e62d52b9eaa272c89b810f413de6` |

Producer-base relation RECOMPUTED (not trusted): `git merge-base
--is-ancestor 772d0bb9 64499dfa` succeeds; `git diff --name-only
772d0bb9 64499dfa` = exactly `docs/core/STATUS.md`,
`docs/user/SUPERVISOR_REMINDER.md`, `docs/user/USER_DIALOGUE.md`
(docs-only), so every production Go source byte E02 walked is identical at
both commits. The gate is re-executed by `build.py` on every run
(`scope_compat_gate`).

## Inputs (sha256 pinned, verified at load)

| artifact | sha256 |
| -------- | ------ |
| `zcode_docs/artifacts/ZSB-I02/type_dossiers.json` | `4bf941b11ba52aeffd850c431d2a059741e9138aa8bd36da1a7deee612ef9622` |
| `zcode_docs/artifacts/ZSB-E02/nodes.json` | `c4686ad0dcabc9816b66f76709421a68adedc50074e6253f0b233281edc51720` |
| `zcode_docs/artifacts/ZSB-E02/type_to_referenced.json` | `3b3ba95fe7b60ea235818ab32dc5f4f655445349f4b3431fd5881832533116a3` |
| `zcode_docs/artifacts/ZSB-E02/referenced_to_type.json` | `e1c4f7a0fde684e8af3f5d0c204c284bc6accbe664f5e92c1acad894f2b401e0` |
| `zcode_docs/artifacts/ZSB-E02/non_xui_type_references.json` | `5076cfa3c0b5045c0a69455878949e6ca671f0c1da5c0c3f7e6eb1d447e9fe09` |

## Gates run and results

| gate | result |
| ---- | ------ |
| input sha256 pins (5 inputs, hash+parse first) | PASS (load-time) |
| scope compat: ancestor + docs-only intervening diff (recomputed) | PASS (3 docs/** paths) |
| E02 provenance self-consistency + producer count fields | PASS |
| duplicate keys (object namespaces, node identities, non-XUI facts) | PASS (0) |
| spine key reconstruction (836 ZSB-I02 keys) | PASS (0 failures) |
| independent key-universe rebuild (spine + 584 E02 node keys) | PASS (verify.py) |
| identity agreement (canonical-position conflict) | PASS (0 disagreements; all 584 nodes join) |
| missing endpoints (all edge/non-XUI endpoints resolve to E02 nodes) | PASS (0) |
| role vocabulary + site_count == len(sites) | PASS (0 violations) |
| edge inversion: forward view == reverse view (609 (src,dst,role,site) edges) | PASS (identical sets, both directions empty diff) |
| nodes.json outgoing_site_count vs forward-view sums | PASS (584/584) |
| accounting: spine 836 = 162 attached + 422 function-signature explicit + 252 absent | PASS |
| accounting: edges 609 incoming verbatim = full frozen set; 150 outgoing verbatim = named-type-source set | PASS |
| accounting: non-XUI 1110 unique facts, 492 sources, all grouped once | PASS |
| negative gate tests (`gate-test.sh`, 12 cases incl. drift/duplicate/position/role/inversion/scope) | PASS (all exit 1, no output) |
| representative source checks at `64499dfa` (`source-check.sh`: 75 files, 2705 lines in range + 16 fixed line/column samples) | PASS |
| independent verification (`verify.py`, 26 checks) | PASS |
| two isolated builds byte-identical and equal to committed artifacts | PASS (4/4 files `cmp`-identical) |
| allowlist (`git diff --name-only` vs issue allowlist) | PASS |
| `git diff --check` | PASS (no whitespace errors) |

## Outputs (committed artifact hashes)

| artifact | sha256 |
| -------- | ------ |
| `zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json` | `7ff1c7744eb362d4ce8293197a79267b5c5beeba7c9a9da1a266d792fddfd847` |
| `zcode_docs/artifacts/ZSB-J02/non_xui_references.json` | `b82453cc9f3ee9028fe716b574e456d4fbbebc8392b6ed06a3203cccff994318` |
| `zcode_docs/artifacts/ZSB-J02/unmatched.json` | `4e641357eb351242163e6facb2554b1780d61755703445d76af9c285ace35585` |
| `zcode_docs/artifacts/ZSB-J02/summary.json` | `6e82c52bfb8a03d7641dd8f6de3e9bb4432596712f943720f409911039320205` |

## Headline numbers

Spine 836 ZSB-I02 declaration keys; 584 E02 nodes all joined by exact
rebuilt-key equality (0 fuzzy joins); 162 named-type neighborhoods attached
(150 outgoing + 609 incoming site-edge records verbatim); 422
function-signature nodes joined-but-not-attached (explicit, outgoing 459
site edges carried once as source endpoints under referenced types);
252 absent counterparts (219 const + 32 var + 1 test-file interface);
609 site edges / 582 distinct node pairs, roles {element 157, embedded 3,
field 88, parameter 158, receiver 117, result 84, underlying 2}; 1110
non-XUI facts (predeclared 931, external 147, type_param 32) carried
verbatim, never as edges.

## Reproduce

```
zcode_docs/tools/ZSB-J02/run.sh <repo> f1bb635d31e3da06173821511014686e59c4bbea <out-dir>
zcode_docs/tools/ZSB-J02/verify.py --repo <repo> --mailbox f1bb635d... --artifacts <out-dir>
zcode_docs/tools/ZSB-J02/source-check.sh <repo> 64499dfa... <out-dir>
zcode_docs/tools/ZSB-J02/gate-test.sh <repo> f1bb635d...
```

python3 stdlib only; no network; no writes outside the out-dir; inputs are
read as git blobs of the pinned mailbox commit, never from the working
tree.

## Repair (rework of `gate-test.sh`, Codex fixed-head review 2026-08-16T03:52Z)

The committed harness was not fail-closed: it omitted `set -e`, did not
check the case 1-2 setup steps (clone/checkout/tamper/commit), and
`expect_fail` accepted any later `GATE FAIL` diagnostic instead of the
intended case-specific gate, so a setup failure (e.g. a valid
partial/promisor checkout) could yield a PASS-looking summary. Repaired
in place, same 12 cases, no tool redesign and no artifact change:

* `set -euo pipefail` plus an explicit `require` wrapper abort the whole
  harness with exit 1 on ANY setup failure (clone, checkout, tamper,
  add/commit, rev-parse), printing `SETUP FAIL: <step>`.
* every case now asserts its intended diagnostic verbatim: cases 1-3 via
  the strengthened `expect_fail <case> <expected-diagnostic> ...`
  (case 1 `input drift for ZSB-E02 (zcode_docs/artifacts/ZSB-E02/nodes.json)`;
  case 2 `referenced_to_type.json' does not exist in`; case 3
  `but not in '0000000000000000000000000000000000000000'`), cases 4-12 via
  a per-case marker checked against the fired diagnostic (the in-harness
  Python asserts were already case-specific and are unchanged).

Fresh results on the repaired head: all 12 negative gates PASS (intended
gate fired, exit 1, empty out-dir); simulated setup failures (bad repo
arg, unknown mailbox arg, broken tamper anchor) each abort with
`SETUP FAIL` and exit 1 with no case results; a deliberately wrong
expected marker makes the corresponding case FAIL and the harness exit 1
(the previously accepted any-GATE-FAIL behavior is gone). Inputs,
`build.py` and the four committed artifacts are untouched; two fresh
isolated rebuilds remain byte-identical to the committed artifacts
(hashes above) and `verify.py` still passes all 26 checks.
