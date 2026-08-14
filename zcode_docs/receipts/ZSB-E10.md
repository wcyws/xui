# ZSB-E10 receipt — Go JSON codec type-flow index

- **Issue:** wcyws/xui #447 (ZSB-E10) — Go JSON codec type-flow index
- **Task ID:** `ZSB-E10`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh`)
- **Branch:** `zcode/ZSB-E10-go-json-codec-type-flow-index`
- **Worktree:** `/work/zcode-wt/E10`
- **Mailbox base (worktree HEAD):** `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` (PR target `zcode/docs-mirror`)
- **Read-only frozen SOURCE base (analyzed):** `772d0bb93401e62d52b9eaa272c89b810f413de6`
- **blocked_by:** none
- **Conventions:** modeled on `zcode_docs/tools/ZSB-C01/` (canonical Go tool present at the mailbox base; `ZSB-E01` is not present there)

## Value

An exact offline index of **encoding/json codec type-flow sites** in XUI
production Go code: `json.Marshal`/`MarshalIndent`, `json.Unmarshal`,
`json.NewEncoder`(+`Encode`), `json.NewDecoder`(+`Decode`) and every use of
`json.RawMessage`, mapped to their statically known input/output types for DTO
navigation **without defining any contract**. Pure mechanical facts —
enclosing declaration, expression static type, pointer/value form,
dynamic/unresolved status, receiver-to-constructor linkage — recorded
separately instead of guessing. No DTO/field-requirement/API-compatibility
inference.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `772d0bb93401e62d52b9eaa272c89b810f413de6` |
| mailbox base (PR target / worktree HEAD) | `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` |
| module path | `github.com/wcyws/xui` |
| go directive | `1.25.0` |
| prod_go_file_count | `83` |
| prod_go_files_sha256 | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` |
| go_mod_sha256 | `57017f61a88feaaab8d08b1880d0cf35f55fb06cf42f208e2a6ec64171c3eeaf` |
| go_sum_sha256 | `774c268ff622c6dcc469c7c019a54061c2c04de766d2634b6762c4fa4b551076` |
| inputs_sha256 (prod files + go.mod + go.sum) | `053b0c1019f02ed6c62f1b008c0e1f01008d9a5b4235c45d136c1d2f0247e2a8` |
| package_count | `26` |
| codec_site_count | `13` |
| raw_message_site_count | `8` |
| other encoding/json call count | `2` |
| generated files excluded | `0` |

`prod_go_files_sha256` is the sha256 over the concatenation of
`relpath\n<file-content-sha256>\n` for every production file (sorted);
`inputs_sha256` folds in `go.mod`/`go.sum` the same way. Both were recomputed
independently with shell (`git ls-tree`/`git show` + `sha256sum`) by
`verify.sh` and match the generator's values exactly (see
`artifacts/ZSB-E10/ast_scan_reconciliation.json`). Inputs: git-tracked
production `*.go` plus `go.mod`/`go.sum` at the source base; excluded
`*_test.go`, `vendor/` (none present), generated files (0 found), sidecar
`zcode_docs/**`.

## Tool

`zcode_docs/tools/ZSB-E10/` — Go generator (`main.go`, `go.mod`
`module zcode_docs/tools/ZSB-E10`, `go 1.25.0`, `go.sum`, `README.md`,
`run.sh`, `verify.sh`, plus the independent stdlib-only cross-check
`astscan/main.go`). Uses `golang.org/x/tools/go/packages` with
`NeedName | NeedTypes | NeedTypesInfo | NeedSyntax | NeedFiles | NeedDeps |
NeedImports | NeedModule`, `Tests:false`, `BuildFlags:[-mod=readonly]`. All Go
caches are kept OUTSIDE the repository (temp dir, or `$ZSB_E10_CACHE_DIR`);
deps downloaded once, then offline (`GOPROXY=off`, `GOFLAGS=-mod=readonly`).

```
./run.sh    <frozen-checkout> <source-commit> <out.json> [out.tsv]
./verify.sh <frozen-checkout> <source-commit> <artifact.json> <out-reconciliation.json>
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-E10/main.go` | `3269839ae2d8c10857164e45e58f30ca5565ea2101d4505d16c7278884bc9de9` |
| `tools/ZSB-E10/astscan/main.go` | `54a8cf95a5e4d0cfdf2e6db8bff3b93ea966fed83aeb16c8884670e0aa93328e` |
| `tools/ZSB-E10/go.mod` | `bd8631b7d93da20593a9c8cf161ff3baca4bae7ff32e61cd13d2925d30c9d7d3` |
| `tools/ZSB-E10/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-E10/README.md` | `77c4ed97d2bc4c0934a20dfe7fe5d174b4f34f54152e1bde336acf51efedc4bb` |
| `tools/ZSB-E10/run.sh` | `132faf54ce614f7110d62acd468a90ad269180c70d546a9f5b73c7463003b0ab` |
| `tools/ZSB-E10/verify.sh` | `e30929acad681053880734bca5e711d97d62cf14c7bccdc0f7bce74c2ba48a72` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-E10/json_codec_type_flow.json` | 24988 | `ef36e353b16fd8d1acff85186a1ceef70250392387330268acc7e91e6762c4d9` |
| `artifacts/ZSB-E10/json_codec_type_flow.tsv` | 4942 | `7e045b8611d729a3bccaa194f99361c589c423aeb1e306d6b8217258957848f9` |
| `artifacts/ZSB-E10/ast_scan_reconciliation.json` | 2799 | `f7f344cd5d9fcda0885bb46aa9abce50c6ac5df90b0608f71960528234b54ddb` |

JSON shape: canonical JSON (indent 2, **sorted keys**, trailing newline;
no timestamps/host paths) with a stable `meta` block (task_id,
source_base_commit, module_path, go_directive, all four input hashes,
package_count+packages, codec/raw/other counts, counts_by_kind,
operand_status_counts, raw_message_context_counts, linkage_status_counts,
site/resolution/dynamic-unresolved/linkage/pointer-form models, exclusions,
context_tags) plus three sorted arrays:

- `codec_sites` (13): `marshal` 3, `unmarshal` 2, `new_encoder` 1,
  `new_decoder` 2, `encoder_encode` 1, `decoder_decode` 4 — each with kind,
  function, package, repo-relative file/line/column (callee identifier
  position), `enclosing` declaration (kind/receiver/name/position), every
  argument (`expr`, static `type`, `pointer_form`, `element_type`,
  `interface`, `status`, `is_operand`), `operand_index` (0 for
  marshal/Encode; 1 for the Unmarshal function; 0 for the Decode method whose
  receiver is not an argument; −1 for constructors), Encode/Decode `link`
  (form/status/constructor sites), and constructor `linked_calls`.
- `raw_message_sites` (8): `struct_field` 5, `result_type` 2,
  `type_switch_case` 1 — each with context, parent node, field name and
  enclosing declaration.
- `other_encoding_json_calls` (2): `encoding/json.Valid`
  (`internal/contracts/bundle/bundle.go:168`, arg
  `encoding/json.RawMessage`) and `(*encoding/json.Decoder).UseNumber`
  (`internal/xraymodel/ir/fingerprint.go:313`) — recorded so ALL
  encoding/json calls reconcile.

Operand status over the 10 operand-bearing codec sites: `resolved` 7,
`dynamic` 3; linkage over the 5 Encode/Decode sites: `resolved` 5 (1 inline,
4 variable→constructor). TSV is a flat view of all rows (`category` =
codec/raw_message/other_call; trailing empty fields trimmed, so the file
carries no trailing whitespace and `git diff --check` is clean).

## Object-identity resolution proof

Call sites match `Info.Uses` of the callee identifier against the canonical
`encoding/json` objects looked up once from each analyzed package's imported
package scope (`Marshal`, `Unmarshal`, `MarshalIndent`, `NewEncoder`,
`NewDecoder`, `Valid`) and from the `Encoder`/`Decoder` named types' method
lists (`Encode`, `Decode`, `UseNumber`); `RawMessage` sites match
`Info.Uses` against the canonical `RawMessage` TypeName; receiver-variable
linkage uses `Info.Defs`/`Info.Uses` object identity on the variable. **No
name/text matching** — e.g. the non-json `Encode`/`Decode` calls in
`internal/controller/credentials/*` (codec interface methods) and
`internal/xraymodel/security/reality_short_id.go:31` (`hex.Encode`) are
correctly absent because their objects resolve elsewhere. Spot-checks against
source (file:line shown verbatim):

- encode → `cmd/xnode/bootstrap.go:128`
  `return json.NewEncoder(w).Encode(r)` in
  `func printInitResultJSON(w io.Writer, r install.InitResult)` — operand
  `r` type `github.com/wcyws/xui/internal/node/install.InitResult`
  (`internal/node/install/types.go:92`), value form, resolved; link
  `inline` → NewEncoder at the same site.
- encode → `internal/contracts/bundle/bundle.go:235`
  `return json.Marshal(w)` in `func (b *Bundle) MarshalJSON()` — operand `w`
  type `bundle.wireBundle` (declared `bundle.go:117`), value, resolved.
- decode → `internal/controller/httpapi/common/decode.go:96`
  `if err := dec.Decode(dst); err != nil` in
  `func DecodeJSON(r *http.Request, dst any)` — operand `dst` static type
  `any` → status **dynamic** (recorded, not guessed); link `variable`
  → `json.NewDecoder(body)` at `decode.go:93`.
- decode → `internal/contracts/bundle/bundle.go:242`
  `if err := json.Unmarshal(data, &w); err != nil` in
  `func (b *Bundle) UnmarshalJSON(data []byte)` — operand `&w` type
  `*bundle.wireBundle`, pointer form, element `bundle.wireBundle`, resolved.
- decode → `internal/xraymodel/ir/fingerprint.go:315`
  `if err := decoder.Decode(&v); err != nil` in `canonicalizeJSON` (`var v
  any` at :314) — operand `&v` type `*any`, pointer, element `any`,
  **dynamic**; link `variable` → `json.NewDecoder(bytes.NewReader(raw))`
  at `fingerprint.go:312`.
- raw_message → `internal/xraymodel/ir/types.go:133`
  `ProtocolConfig json.RawMessage` — `struct_field` of `InboundConfig`;
  also `bundle.go:106` (`ComponentDescriptor.JSON`), `bundle.go:198`/`:208`
  (method results `XrayJSON`/`TrafficPolicy`, `result_type`),
  `fingerprint.go:365` (`case json.RawMessage:`, `type_switch_case`).

## Independent AST-scan reconciliation (all encoding/json calls)

`astscan` (stdlib `go/parser` only — deliberately NOT go/types) scanned the
83 production files, found **7** files importing `encoding/json`, **9**
package-selector calls, **8** `json.RawMessage` selector references and **6**
`.Encode/.Decode/.UseNumber` method-call candidates. `verify.sh` reconciled
every count against the object-identity artifact (all `match: true`,
`pass: true`):

| symbol | ast_scan | generator |
|---|---|---|
| `encoding/json.Marshal` | 3 | 3 |
| `encoding/json.MarshalIndent` | 0 | 0 |
| `encoding/json.Unmarshal` | 2 | 2 |
| `encoding/json.NewEncoder` | 1 | 1 |
| `encoding/json.NewDecoder` | 2 | 2 |
| `encoding/json.Valid` | 1 | 1 |
| `(*json.Decoder).UseNumber` | 1 | 1 |
| `.Encode` method calls (json-importing files) | 1 | 1 |
| `.Decode` method calls (json-importing files) | 4 | 4 |
| `json.RawMessage` selector references | 8 | 8 |

`verify.sh` also independently recomputed all four input hashes and the file
count with shell `git show` + `sha256sum` (all `artifact_meta_matches: true`)
and wrote the deterministic `ast_scan_reconciliation.json`.

## Determinism / byte-identical proof

Two runs, each into a fresh out-dir with its own fresh
GOCACHE/GOMODCACHE/GOPATH, offline (`GOPROXY=off`, `-mod=readonly`):

| run | checkout | output sha-256 (json) |
|---|---|---|
| A | frozen checkout `/work/zcode-wt/src-E` (HEAD `772d0bb…`) | `ef36e353b16fd8d1acff85186a1ceef70250392387330268acc7e91e6762c4d9` |
| B | fresh `git worktree add --detach` at `772d0bb…` | `ef36e353b16fd8d1acff85186a1ceef70250392387330268acc7e91e6762c4d9` |

`cmp` of both JSON and both TSV outputs → **identical**; a 5-run stress loop
on the same checkout was also byte-identical (all `ef36e353…`); re-running
`verify.sh` reproduces `ast_scan_reconciliation.json` byte-identically. All
sorting is explicit (codec sites by file/line/column/kind/function; raw and
other rows likewise; constructor `linked_calls` sorted strings); JSON is
emitted with sorted keys + 2-space indent + trailing newline; repo-relative
paths only; no timestamps or host paths.

## Provenance gate + mismatch-rejection proof

The generator (and `astscan`) take `-source <checkout>` and mandatory
`-source-commit <sha>` and before any analysis verify (1)
`git -C <source> rev-parse --is-inside-work-tree` == `true`; (2)
`git -C <source> rev-parse HEAD` == `-source-commit` (exact); (3)
`git -C <source> status --porcelain` empty. On any mismatch they exit `1` and
write **no artifact**. Verified on a fresh detached checkout at `772d0bb…`:

| case | command | result |
|---|---|---|
| wrong HEAD | `-source-commit fd5eacae…` on a checkout at `772d0bb…` | exit 1, `HEAD mismatch: …`, **no artifact** |
| dirty tree | add `DIRTY_MARKER` to the checkout | exit 1, `working tree not clean`, **no artifact** |
| not a work tree | `-source <non-git tmpdir>` | exit 1, `not a git repository`, **no artifact** |
| astscan dirty tree | same `DIRTY_MARKER` checkout | exit 1, `working tree not clean`, **no artifact** |

The committed artifact was produced on the clean frozen checkout
(`/work/zcode-wt/src-E`, HEAD exactly `772d0bb…`, clean tree verified before
generation); the mailbox-base worktree `/work/zcode-wt/E10` was never
analyzed.

## Stop condition honored

All **26** production packages loaded and type-checked cleanly (0 errors;
`p.Types`/`p.TypesInfo` non-nil for every XUI package); the union of analyzed
production files equals the 83-file input set exactly; independently
confirmed by an offline `go build ./...` of the frozen source module. Had any
package failed to type-check or any file been missing, the generator would
have stopped and written no artifact (no regex/source-repair degradation).
No field requirements or API compatibility were inferred; dynamic/unresolved
operand facts (`any`, `*any`) are recorded as dynamic, never guessed.
`gofmt -l` empty and `go vet ./...` clean on the generator + astscan.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-E10/main.go
zcode_docs/tools/ZSB-E10/astscan/main.go
zcode_docs/tools/ZSB-E10/go.mod
zcode_docs/tools/ZSB-E10/go.sum
zcode_docs/tools/ZSB-E10/README.md
zcode_docs/tools/ZSB-E10/run.sh
zcode_docs/tools/ZSB-E10/verify.sh
zcode_docs/artifacts/ZSB-E10/json_codec_type_flow.json
zcode_docs/artifacts/ZSB-E10/json_codec_type_flow.tsv
zcode_docs/artifacts/ZSB-E10/ast_scan_reconciliation.json
zcode_docs/receipts/ZSB-E10.md
```

`git diff --name-only fd5eacae…..HEAD` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-E10/**`, `zcode_docs/receipts/ZSB-E10.md`);
`git diff --check` clean. No `main`, `docs/**`, `.github/**`, product code
(`cmd/**`, `internal/**`, `web/**`, root `go.mod`/`go.sum`), migrations, or
another task directory touched; no product dependencies added.

## Verification commands (re-runnable)

```
jq -e . zcode_docs/artifacts/ZSB-E10/json_codec_type_flow.json          # parses
jq -e '.pass == true' zcode_docs/artifacts/ZSB-E10/ast_scan_reconciliation.json
git diff --check                                                        # clean
git diff --name-only fd5eacae5c1bae9cd1002fca32a75e4f70656ef1..HEAD      # allowlist only
sha256sum zcode_docs/artifacts/ZSB-E10/json_codec_type_flow.json        # ef36e353…
cd zcode_docs/tools/ZSB-E10 && ./verify.sh <frozen-checkout> 772d0bb… \
    ../../artifacts/ZSB-E10/json_codec_type_flow.json /tmp/recon.json   # pass=true
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, or another task directory. No architecture, ownership,
schema, migration, contract, readiness, product-completion, security,
compliance, legal, coverage or priority conclusion; no DTO/contract
inference. No labels changed, no PR opened/merged, no `gh`.

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
