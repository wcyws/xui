# HY2 mkcp-legacy native export proof

Original product [Issue #2232](https://github.com/wcyws/xui/issues/2232) and
[Worker Task](../../docs/pm/PM15/workers/hy2-mkcp-legacy-native.md), frozen at
`d08baf411fb08563c0d6f857a5b60091f749b610`. PM15-2232 owns integration and
acceptance. These materials exercise UDP FinalMask packet encapsulation on HY2.

## Fixed source and adopted behavior

The production change adds the mkcp leaf to the existing ordered UDP validator
and routes a single mkcp member through the same chain builder. It reuses F09,
`hysteria2Query`, `headerFields`/`headerString`, native parameter projection,
the existing encoder, F07 ZIP, HTTP and Clients Blob/download consumers.

Read-only Core `/work/xui/reference_projects/Xray-core` is pinned at
`5ca6f4b7d4dc20a881d4330e498892697627ec0c`. The applicable source units are
`infra/conf/transport_finalmask.go` (`MkcpLegacy.Build`, mask loader/build),
`transport/internet/finalmask/finalmask.go`, mkcp original/AES/header config
and connections, all six header serializers, and the HY2 dialer/listener wrap
sites. Empty header/value selects original; a nonempty value with empty header
selects AES128GCM with the original UTF-8 password. The six case-insensitive
headers are dns/dtls/srtp/utp/wechat/wireguard. Value on the five non-DNS headers
is ignored by Core but retained in the exported file. No trimming or default
writeback occurs.

DNS eligibility uses the fixed `packDomainName(domain+".", buffer256)` byte
construction, including escaped dots/backslashes, empty labels and Unicode.
The copied function is MPL-2.0, linked to its exact source commit in the leaf
file; its name changes and explanatory comments and the empty default branch
are omitted. The caller also rejects an offset beyond
the buffer because the fixed constructor slices that offset. A 64-byte label
is unsupported, as is a 255-byte four-label name whose returned offset is 257.
The 63-byte label and 254-byte name remain eligible. This is not a general DNS
validator and does not replace Core semantics with theoretical DNS limits.

Panel `/work/xui/reference_projects/MHSanaei__3x-ui` is pinned at
`2730e4d071ae7d05225d44930463fccfa89b630e`. Read the mkcp form/schema and
`streamData`/`genHysteriaOutbound`/global-mask call sites. Adopt the native HY2
stream shape and explicit mkcp leaf fields; do not copy GPL panel code or global
defaults. Public latest files were independently read at Core
`3d3a5041593ff1ddae7b7742c6bd85f62c6ab848` and panel
`e535df03745c5ad003ae48e812024eb5fdc2124d`: mkcp Build and DNS construction are
unchanged, while the latest mask-manager UDP API differs and is not adopted.
Latest panel UI/control-flow differences do not change the fixed leaf contract.

## Directed production checks

Use caller-owned caches and temporary directories under a new proof root:

```sh
GOCACHE="$DEPS/go-cache" GOMODCACHE="$DEPS/go-mod" GOTMPDIR="$DEPS/go-tmp" TMPDIR="$DEPS/tmp" \
  /usr/local/go/bin/go test ./internal/controller/export ./internal/controller/httpapi/export \
  -run '^TestMkcpLegacy' -count=1
```

Tests use public native export, real SQLite repositories/frozen compilation,
static HTTP and All Clients HTTP. They cover single/default/null values, all
headers, byte DNS boundaries, ordered duplicates/Sudoku placement, precise bad
leaf and metadata paths, applied history versus current saved source, current
Binding, original ZIP entry bytes, whole-ZIP null and SQLite `query_only`.
They do not rerun the already accepted full mask matrix.

The original single native RED is retained. Public SQLite/HTTP baseline RED
uses a Go overlay containing only the two unchanged production files from
`d08baf41`; the baseline files and overlay stay in the caller's private root.
Current production is tested without that overlay. Fixture setup failures and
subsequent corrected checks remain recorded separately from the product RED.

## Local material preparation and invocation

The caller supplies both **NEW_ROOT** and **DEPS**. Worker uses its own new
`.local/hy2-mkcp-legacy/`; PM must use its own successor directory. No private
PM path is built into the runner. Do not supply another Role's DB, fixture,
expected output, key, runtime root or dependency directory.

Before product output, independently author and seal:

- input schema `xui-hy2-mkcp-legacy-proof/v1` with original helper fixture fields
  and Document `schema_version` string `xui-draft/v1`;
- expected schema `xui-hy2-mkcp-legacy-oracle/v1`, same fixture_id, complete
  `native.x`, `native.zip_x`, `native.y` objects and full fourteen
  fields in each `compile.x` and `compile.y`;
- `upload.bin` and `expected-download.bin`, with independent byte/hash facts
  in `expected.payloads`.

The runner substitutes only the declared certificate paths and fresh leaf DER
pin tokens. All other expected fields are literal. `identity_y` contains the
four mutable Client fields (name/email/vless_uuid/hy2_auth); statistics identity
remains the original immutable identity. `negative_control.index` selects an
AES mkcp member with empty header and a nonempty value anywhere in X's original
array; `negative_control.value` supplies the independently authored wrong value.
The bounded control changes only that value and retains the array order. Author the
Freedom allow rule for exactly the loopback marker address/port; the fixed
Core otherwise blocks private destinations. All selected ports must be free.

DEPS contains exact tracked `web/` sources with `npm ci` dependencies,
`browser/node_modules/playwright`, caller-owned Go/npm/tmp caches, and `xray`.
The runner uses local `/usr/bin/google-chrome`. Official Xray 26.7.28
`Xray-linux-64.zip` has SHA256
`8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40`;
extracted binary SHA256 is
`64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`.
Download the official release into the caller's new root, verify both hashes,
and preserve its version output. No Core source or go.mod dependency is added.

```sh
node tools/hy2-mkcp-legacy-proof/run.mjs build INPUT EXPECTED NEW_ROOT DEPS
node tools/hy2-mkcp-legacy-proof/run.mjs run INPUT EXPECTED NEW_ROOT DEPS
```

Build copies/seals input and payloads, verifies SPA sources, typechecks/builds
the real SPA, builds Controller with an embed overlay and directly builds the
original tracked `tools/hy2-udp-mask-chain-proof/prepare.go`. That helper runs
`init` and `document-wire`. A fresh local-only fixture key/provider is created
inside NEW_ROOT to satisfy the normal repositories; no SSH command, connection,
trust confirmation or remote operation is performed. Exact source hashes,
commit, binary build info, commands/exits and resolved literals are sealed.
Chrome temp files use an open-directory descriptor under `/proc` naming the
same DEPS/tmp directory, so its Unix singleton socket fits the path bound in
deep assigned worktrees. Files still reside in the caller's own directory.

Run uses the real browser FinalMask form and Save, stops/reopens Controller on
the same DB/key, opens a new browser profile, compares the saved document and
the full Compile response, and retains the original complete compiled server
JSON. Clients saved_draft preview and download must match the same response
artifact bytes; ZIP download and both extracted entries must also match their
original artifacts. The original full server JSON and unedited Blob/ZIP entry
files are actually consumed by the fixed official local Core pair. Upload and
download bytes must match. A changed AES value must fail within one finite
eight-second traffic attempt without reaching the marker, then the original
Blob must succeed unchanged. Y Save/reopen/full Compile/current identity native
export and raw/base64, Binding-disabled and whole-ZIP-null qualifications are
recorded. No second functional POST is used to manufacture a browser download.

## Real Node invocation under a fresh PM grant

The same files accept one explicit `PM_RESOURCE` after DEPS. Its schema is
`xui-hy2-mkcp-legacy-resource/v1`; control_owner and writer are PM15-2232.
SUP coordinates the actual available VM, fresh SSH host identity, boot/machine
identity, exact remote_root and canonical custody/return scope under the
existing authorization. No VM request is made by build. Do not copy an old
task's grant or credentials, or treat an old no-writer observation as current.

The resource contains host/ssh_port/user=root, caller-accessible key_path and
known_hosts_path with their SHA256 and host_key_algorithm, a grant reference,
the exact ports object, and custody_manifest_path/custody_manifest_sha256/
custody_object_count. The installed allocation also supplies canonical_before
(nine protected roots and 21 object entries), canonical_object_count, units_before,
ssh_before and auth_metadata_with_key after the single permitted temporary key.
These are resource facts, independent of the sealed
business input and oracle; keep authentication contents private.

```sh
node tools/hy2-mkcp-legacy-proof/run.mjs build INPUT EXPECTED NEW_ROOT DEPS PM_RESOURCE
node tools/hy2-mkcp-legacy-proof/run.mjs run INPUT EXPECTED NEW_ROOT DEPS PM_RESOURCE
```

Build also produces xnode/xnode-agent and uses the real resource for the normal
SSH credential repository; only the already declared certificate paths and
leaf pin tokens resolve differently. Run reuses the tracked mask-chain proof's
necessary SSH/CLI bootstrap/systemd control unit, with current #2232 resource
facts in place of its old hardcoded grant. The old material is unchanged.

The real UI confirms the fresh SSH fingerprint, saves/reopens/compiles X,
performs one explicit Push, and verifies the six succeeded apply stages, Task
and Node revision/runtime and fixed Core hash. Clients **applied** export rows
use F01's `observed_allow` state when the matching revision and
selected limits are confirmed; `applied` belongs to the Node apply receipt.
Their original Blob and second original ZIP entry must pass bidirectional
bytes. The declared single AES wrong-value control then fails and the
unmodified Blob succeeds.
Save-only Y is reopened and fully compiled; saved Y uses current identity,
while applied X retains its original revision/auth and reports identity change.
The original Binding/format/whole-ZIP rules remain part of that same chain.

Reserve compares every granted canonical entry and preserves the original
objects by rename under the new run root, retaining bytes and inodes. Bootstrap
uses the unchanged official ZIP. Cleanup stops owned processes, retains this
run's canonical objects and state, and returns the original objects and units
against the fresh before snapshot. Only this run's evidence is downloaded;
original opaque canonical trees remain on the VM. The caller then removes only
its temporary public-key addition and restores the original auth metadata. Unknown remote mutations or a pending Push preserve the
original request and Controller; resolve those facts before further control.
Runner material completion is separate from PM independent review/acceptance.

## Evidence and remaining normal chain

W15-2232 first preflight, independent fixture seals, fixed source comparison,
original RED/setup errors and directed GREEN live under its new
`.local/hy2-mkcp-legacy/`. Original fixture was preserved; before consuming any
functional output, `fixture-v2` corrected the statistics-identity expectation
against the actual four-field ClientPatch contract. Before any normal output,
`fixture-v3` corrected only the Document schema string; its three native and
two full Compile expected objects are unchanged from v2. The first build's
prepare/init type error and its entire root remain preserved. Test fixture
corrections also preserve the original failure logs. Build/run results must be reported
with their actual root, exact source commit, full response files, traffic
commands/exits and cleanup; an exit zero or config-test alone is insufficient.
The first normal attempt in `build-normal` stopped before Save when Chrome's
deep TMPDIR singleton socket exceeded its Unix path limit (SIGABRT). Its raw
error and Controller cleanup remain preserved; the descriptor adaptation does
not alter input or expectations. The one corrected attempt is retained at
`normal-corrected`, built at `eea54d401c2c421ea272dd41413b20577c584dee`.

That attempt passed browser FinalMask Save-X, same DB/key Controller reopen,
fresh browser reread, the full literal fourteen-field Compile-X comparison,
Clients saved_draft preview and the unedited original Blob download. The
official Core consumed the original complete server JSON: config-test exited
zero and the actual server process started. The material then hung because
`normalNative.start` registered the `spawn` listener after awaiting log closure,
missing the already emitted event. No client Core, traffic, ZIP, negative
control, restore or Y step ran. This is a runner defect, not product proof of
the unexecuted steps. The minimal listener-order correction is committed for
PM review and has syntax validation; it has not been rerun.

`normal-corrected/manual-cleanup.json` records the exact runner/Controller/Core
PID, starttime, executable/arguments, fixed binary and original server hashes,
SIGTERM actions, disappearance after children were reaped, and all five
released TCP/UDP ports. This hung run ended by controlled SIGTERM, not exit zero.
Original fixture seals and files remain unchanged; no actual output was used
to modify the sealed expectations.

PM integrated the four Worker commits into the original product branch at
`82227ca5`. PM's own directed Go checks passed. Its private inputs, key, complete
native/Compile expectations and payloads belong to the successor's own root;
Worker fixtures or output are not PM's oracle. PM kept the original seals and
corrected only source-contract mistakes in fresh versions: before PM functional
output, v3 replaced the invalid statistics-identity PATCH with a declared mutable
UUID and retained the immutable statistics identity. After r1 stopped, v4 changed
the two empty `validation.findings` expectations from null to [] using the full
`ir.ValidateGraph`/BuildNodeIR/CompileNode/HTTP producer source. It did not copy
the observed response into the oracle or weaken the complete literal comparison.

PM `pm-normal-r1`, built at `ef4ceff6`, passed Save-X and same DB/key reopen and
retained the full Compile-X response. It stopped only at the independent empty
findings expectation; Blob/Core/ZIP/negative/Y were not executed. Original v1-v3,
r1 response and failure remain in place. Both Controllers exited and PM verified
their disappearance and all five released ports.

The one bounded PM `pm-normal-r2` used the sealed v4 and source
`4e5803b03489e396478c97c7cb1be83cc21a55ad`. Save-X, fresh Controller/profile reread,
the complete fourteen-field Compile-X and the original single-POST Clients
preview/Blob comparison passed. Original Blob: 2883 bytes, SHA256
`dd5e107c6c99b1a0ba8c2ae57f17f48e7b391090f93fc7fbfe6f3ece18d6aad7`;
original complete server JSON: 5962 bytes, SHA256
`565dbd06ae9ba2b75fddc8ed16066e136203377e45d5d7a841cfaacb7fb4a9e4`.
Both official Core processes loaded these original files, passed config-test and
actually started. First traffic failed: curl exit28 after 8001ms, zero response
bytes and `marker_count=0`. At that checkpoint the cause was undetermined; the readiness warning
about `xui-api` is not established as its cause. ZIP, negative control/restoration
and Y did not execute. There is no successful bidirectional or complete normal
claim. The raw traffic command retains exit28; `failure.json` retains the later
ENOENT when the material read a nonexistent response file. The current material
checks curl success before that file read to expose the first failure, has syntax
validation and has not been rerun. This change does not fix the transfer.

The r2 cleanup and PM's independent post-run receipt confirm both Controllers
and both Core processes exited, all four PIDs disappeared, all five ports were
released, the marker closed and original file hashes stayed unchanged. Every
previous root, seal and failure is preserved. No third functional run is part of
this interval; the next finite point is source-backed diagnosis of the actual
first traffic failure, followed by an explicitly bounded original-file run.

The later user-authorized diagnosis confirmed Core's default private-target
block for hysteria: direct marker upload/reply passed, while the server logged
the blocked loopback destination. PM v5 added only an explicit allow for its
own single marker to the source-authored complete Freedom outbound in X/Y;
the three native literals, identities, masks and payloads remained unchanged.
The original r2 timeout and separate diagnostic failure remain preserved.

PM `pm-normal-r3`, built from `a6ad333a4ec8cac36fbc97fdd31c4a2a9e3bb437`,
then passed both Save/reopen/full fourteen-field Compile comparisons, original
Clients Blob and both ZIP bytes, fixed official Core bidirectional consumption
of the original Blob and second ZIP file, single AES wrong-value failure and
unchanged Blob restoration, Y and original qualification flow. PM separately
verified the complete literals, original files, eight exited processes, five
released ports, all 1519 sealed source files and three binaries. This closes
the local saved_draft chain; real Push/applied and final acceptance remain
separate steps under the current finite Task interval and resource grant.

## PM real Node result and independent review

PM `pm-real-normal-r1` built from `94c4d687efac62aec75441435cc5f33b933d9126`
and ran once on the granted VM23 root. Normal SSH trust/CLI bootstrap/Agent/systemd,
X/Y Save and fresh Controller/profile reread, both full 14-field Compile results,
one explicit Push with all six stages succeeded/applied and actual runtime
revision/identity, original applied Blob and second same-ZIP file consumption,
complete bidirectional payloads, one AES wrong-value control and unchanged Blob
restoration, saved Y/historical applied X and current qualification passed PM's
independent review against the original sealed v5 full literals and payload bytes.
Build/run exited 0. The PM separately checked 1519 sources and five binaries;
runner flags or config-test exit 0 were not used as acceptance.

The installed canonical baseline was preserved and restored byte/hash, owner,
mode, mtime and inode exactly; original SSH/auth and enabled/inactive units were
restored, all original own PID/starttimes and ports cleared. New run evidence,
state and installed objects remain preserved under the assigned remote root;
older original canonical state was neither parsed nor downloaded. The single
temporary public key was removed and original authorized_keys restored exactly.
The PM stopped onsite writes and returns writer control to SUP at this checkpoint.
PM final product review is qualified. PM owns the original product merge and
W4112 acceptance; SUP checks full PM delivery and accepts PM. Actual lifecycle
is recorded in the original Issue and role-mailbox; this result does not authorize
a second normal. Original run failures and two PM review-script
assumption errors remain preserved; they did not alter product, oracle or run bytes.

## Original Worker interval reflection and PM continuation

This section records the original first Worker return. The user-authorized
current PM interval and r3 result above supersede its ended local run boundary;
the original request, source facts and unexecuted-step history remain preserved.

The first production checkpoint is mailbox message 4106. Production is inside
the original nine-file allowlist and directed SQLite/HTTP checks pass; the
actual normal artifact evidence above is only X through the started server.
Material preparation errors plus the runner lifecycle defect triggered the
assigned review boundary. After the one corrected local attempt, Worker stops
new runs and returns the original task to PM; no second correction run is
authorized by this handoff.

Continuation would directly reuse the fixed byte qualification, current
production tests and sealed X native/Compile facts, but another material run
needs a fresh bounded decision after these concrete defects. Object, owner,
permissions and production contract remain reliable; unexecuted Y/ZIP/traffic
expectations have not been independently verified. PM's next point is to read
the exact diff and cleanup receipt, review the listener-order correction, and
decide one bounded local material interval or the unique same-task successor.
That interval must start from a new caller-owned root, preserve all existing
roots and seals, and stop on the next material/source/runtime contradiction.

This partial local material ends at a **checkpoint/decision**, with saved_draft
runtime `unapplied` and no applied revision. The remaining local steps are
original Blob/second ZIP-entry bidirectional traffic, the finite AES negative
and original-file restoration, ZIP/qualification flow and Save/reopen/full
Compile-Y/current-identity export. The complete normal chain still needs one
explicit Push with the six succeeded applied stages, Clients **applied** native
JSON/ZIP, real Node/runtime confirmation and PM independent final acceptance.
PM alone decides the next bounded resource interval and integration. No NAS/VM,
Agent/systemd or another user's services are touched by these local materials.
