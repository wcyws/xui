# ZSB-F14 receipt — Go type navigation bundle (join)

- **Issue:** wcyws/xui #487 (ZSB-F14) — Go type navigation bundle
- **Task ID:** `ZSB-F14`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh`)
- **Branch:** `zcode/ZSB-F14-go-type-nav-bundle`
- **Worktree:** `/work/zcode-wt/F14`
- **Mailbox base (worktree start / PR target):** `3ec596f13d83687e4157691b767dabb9d5fd3dee`
- **Declared batch source base (frozen batch contract):** `147231777d3e84e2519df8f27f4166bd506cc8be`
- **blocked_by:** accepted ZSB-E02, ZSB-E04, ZSB-E05, ZSB-C02 artifacts (all
  present and hash-frozen at the mailbox base; nothing else consumed)

## Value

One offline navigation bundle keyed by canonical named type/interface
identity: every E02 named-type declaration with its XUI→XUI structural
dependency edges (roles + reference sites), non-XUI type references and
receiver methods; every E04 named-struct field/tag record; every E05
explicit/embedded/expanded interface method set; every C02 value/pointer
satisfaction pair whose both sides resolve by exact identity. Pure
mechanical join of frozen producer facts (python3 stdlib only, no Go
compilation) — no ownership, contract, provider, consumer or architecture
conclusion is drawn.

## Frozen inputs (all at mailbox base `3ec596f`, gate-verified on disk AND at git HEAD)

| producer | source base (producer-declared) | artifact | sha256 |
|---|---|---|---|
| ZSB-E02 | `772d0bb93401e62d52b9eaa272c89b810f413de6` | `zcode_docs/artifacts/ZSB-E02/nodes.json` | `c4686ad0dcabc9816b66f76709421a68adedc50074e6253f0b233281edc51720` |
| ZSB-E02 | 〃 | `…/ZSB-E02/type_to_referenced.json` | `3b3ba95fe7b60ea235818ab32dc5f4f655445349f4b3431fd5881832533116a3` |
| ZSB-E02 | 〃 | `…/ZSB-E02/referenced_to_type.json` | `e1c4f7a0fde684e8af3f5d0c204c284bc6accbe664f5e92c1acad894f2b401e0` |
| ZSB-E02 | 〃 | `…/ZSB-E02/non_xui_type_references.json` | `5076cfa3c0b5045c0a69455878949e6ca671f0c1da5c0c3f7e6eb1d447e9fe09` |
| ZSB-E02 | 〃 | `…/ZSB-E02/summary.json` | `0ea83f0be4ae8d509318092abdfdc81fef9a934f3413353e8ed217aa635dc83b` |
| ZSB-E04 | `772d0bb93401e62d52b9eaa272c89b810f413de6` | `…/ZSB-E04/structs.json` | `57f25adde3cc9872a76e77977c15f211ad877c60aa13d23027c4a4df844812bf` |
| ZSB-E04 | 〃 | `…/ZSB-E04/fields.tsv` | `fa78cdfab5da431069adccaaf91ba3490b502a4b893862761d5446df27147084` |
| ZSB-E05 | `772d0bb93401e62d52b9eaa272c89b810f413de6` | `…/ZSB-E05/interfaces.json` | `80280561ac1f5a5b1e0cf999356d194380d2433117149c0824aeea511db113a6` |
| ZSB-E05 | 〃 | `…/ZSB-E05/interfaces.tsv` | `5762133342f3b22f52c27d162331806399b8db3427aed0329ad231d58bfa6d34` |
| ZSB-C02 | `7eb22808a8b23309b3a0672a36fb3e179f7bdccf` | `…/ZSB-C02/interface_satisfaction.json` | `d2173f5dc1db147347cf9c9264bbc3487de7d3a5e12e9cc613b7d0874bf20337` |

## Base/hash compatibility (stop-condition check) — result: COMPATIBLE

- `module_path` = `github.com/wcyws/xui` and `go_directive` = `1.25.0`
  identical across all four producers.
- `prod_go_files_sha256` =
  `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8`
  (83 files) declared identically by the production-scoped group ZSB-E02,
  ZSB-E04, ZSB-C02 — the three production-scoped artifacts analyzed
  byte-identical production input despite their different commit labels.
- That group's `packages` lists and `package_count` (26) also agree exactly.
- `go_mod_sha256` `57017f61…c3eeaf` / `go_sum_sha256` `774c268f…55076`
  declared identically by ZSB-E02 and ZSB-E05.
- ZSB-E05's wider scope (153 files incl. `*_test.go`) is recorded as a
  distinct scope fact, never compared against the production scope.
- Recorded per dossier fact container: producer artifact path + frozen
  sha256 + producer's own declared frozen source base commit.

## Fixed rules (mechanical; no name-only joins)

- Canonical key = `package_path + "." + name`; each producer's joinable set
  is verified duplicate-free at that key (duplicate ⇒ hard stop, no output).
- Every join requires exact position agreement on top of the key:
  E04 `kind=named` structs join E02 struct nodes on pkg+name+**file+line**;
  E05 interfaces join E02 interface nodes on pkg+name+**declaration_file+line**;
  C02 sides join on pkg+name+**file+line** (type side vs the E02 named-type
  registry, interface side vs E02 interface nodes or E05 declarations; kind
  disagreement ⇒ hard stop).
- E02 edges/non-XUI references attach only when the producer's full node
  identity tuple (pkg, receiver, name, kind, file, line, column) equals the
  registry node's tuple exactly.
- Identity failures are never joined by fallback: they go to explicit
  `unmatched` sections verbatim with evidence; anonymous E04 structs and
  E02 func/method signature nodes go to `classifications` (never keyed);
  methods attach to their receiver type dossier.
- Determinism: sorted JSON keys, explicit stable array sorts, producer
  declaration order preserved only where the producer declares order as a
  fact (E04 fields, E05 method lists); no timestamps/host paths/env.

## Outputs

- Tool: `zcode_docs/tools/ZSB-F14/{join.py, run.sh, gate-test.sh, README.md}`
  (python3 stdlib only)
- Artifacts:
  - `zcode_docs/artifacts/ZSB-F14/types.json`
    sha256 `7b9f246660f0b3a89a298b85f683c013b38d715d477a14e6435bb16c156beed2`
  - `zcode_docs/artifacts/ZSB-F14/summary.json`
    sha256 `0a4c31ffeaea7524f203bd8448908637eaff8559a07820a65a99049d640cc5d0`

## Result facts (joined from the frozen inputs)

- canonical types keyed: **163** (by kind: struct 117, interface 27,
  basic 10, signature 7, alias 2; 162 from E02 + 1 E05-only test interface)
- structs with E04 fields/tags: **117** (all 117 E04 named structs joined,
  0 unmatched; 13 anonymous classified, never keyed)
- interfaces with E05 explicit/expanded methods: **27** (26 joined to E02
  nodes; 1 unmatched-to-E02 — `internal/node/install.testingT`,
  `test_only=true`, keyed from E05 alone with evidence)
- C02 satisfaction pairs joined (both sides exact): **63** of 126
  (value 37, pointer 26); unmatched type side **63** — every one
  `test_only=true` with the type declared in a `*_test.go` file outside the
  E02 production scope, preserved verbatim under unmatched AND flagged
  `type_side_joined=false` on the interface dossier; interface side
  unmatched: **0**
- E02 named types: 162/162 keyed; E02 signature nodes 422 classified
  (117 methods attached to receiver dossiers, 48 types carry methods);
  161 of 163 types carry dependency facts

## Minimum proof (fresh on the final tree)

- Provenance gate (`zcode_docs/tools/ZSB-F14/gate-test.sh`, throwaway /tmp
  clones; real worktree untouched): tampered-on-disk input → exit 1, no
  output; tampered input committed at HEAD → exit 1, no output; missing
  input → exit 1, no output. **3/3 PASS** (`ALL GATE CASES PASS`).
- Determinism: `run.sh` executed three times (committed location + two temp
  dirs); all three `types.json`/`summary.json` byte-identical (`cmp`) with
  the sha256s above. **PASS**.
- Artifact parse/hash checks: `python3 -m json.tool` parses both artifacts;
  input sha256s re-verified on every run by the gate; no host paths
  (`/work`, `/tmp`, `/root`) inside either artifact. **PASS**.
- Representative dossier source-checks (open input artifacts, compare):
  1. struct `contracts/bundle.Manifest` — E04 field/tag records verbatim,
     E02 declaration node + outgoing edge facts (target/role/sites) exact. **PASS**
  2. interface `controller/credentials.CredentialUpdaterRepository` — E05
     record verbatim (explicit + embedded + expanded methods). **PASS**
  3. basic `contracts/bundle.Slot` on `xraymodel/ir.fmtStringer` — value AND
     pointer forms with required/provided exact. **PASS**
  4. struct `controller/store/credentials.Repository` → interface
     `controller/credentials.CredentialCreatorRepository` pointer-form pair
     exact on both dossiers. **PASS**
- Path allowlist: `git diff --name-only 3ec596f..HEAD` contains only
  `zcode_docs/tools/ZSB-F14/**`, `zcode_docs/artifacts/ZSB-F14/**`,
  `zcode_docs/receipts/ZSB-F14.md`. **PASS**.
- `git diff --check` clean; worktree clean after commit. **PASS**.

## Exclusions honored

No changes to main, docs/**, cmd/**, internal/**, migrations/**, web/**,
go.mod, go.sum, .github/**, other zcode_docs task dirs (the four input
artifact dirs were read only), /root/.codex, /work/codex-env. No GitHub
labels, PRs, pushes or comments. No product dependencies added. No
ownership/contract/provider conclusions.
