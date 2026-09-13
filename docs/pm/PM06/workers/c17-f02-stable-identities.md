# C17-F02 — Stable identities in actual inbound compilation

PM06 / [Function #1211](https://github.com/wcyws/xui/issues/1211) / [product PR #1212](https://github.com/wcyws/xui/pull/1212) / [tracking #298](https://github.com/wcyws/xui/issues/298).

## Delivered contract

```go
func CompileInbounds(inputs []inbound.InboundIR, identities []ClientStatIdentity) (CompiledInbounds, error)
// ClientStatIdentity{ClientID, XrayUserStatIdentity}
// CompiledInbounds{JSON []map[string]any, ClientIdentities []ClientIdentity, InboundBindings []InboundBinding}
// ClientIdentity{ClientID, CoreEmail}
// InboundBinding{InboundID, Tag, Protocol, ClientIDs}
```

The caller projects explicit persisted identities from the same frozen C09-F08 view. The compiler joins exact ClientIR.ID, copies client slices, renders original identity spelling as Core email, and preserves input labels/credentials. JSON, deduplicated client identities and actual inbound members/tags/Core protocols come from one compilation. Wire protocols are `vless` and `hysteria`.

Missing required identity/tag, contradictory mappings, renderer failure, and repeated lower-email members within one VLESS inbound return a zero CompiledInbounds. Case-folding is not a global identity convention. Duplicate identical identity-table rows may deduplicate. There is no identity generation, fallback, managed parallel API, DB or SSH operation.

## Scope and integration

- PM/integrator: `01a09950-0a1d-7af0-a913-de33177dcd8a`, assigned `/home/capi/.codex/worktrees/e230/xui`; Supervisor `01a09948-5140-7d81-b776-dc265f309646`.
- Formal Worker: `01a09951-d664-7133-bc1f-03b4a94ba176`, assigned `/home/capi/.codex/worktrees/6cc7/xui`; native create/read/wait confirmed a recoverable active task, then normal completed/idle. list_threads did not list it during work; this display limitation was reported to Supervisor, not treated as evidence of another task or replacement.
- Actual settings verified: PM Astra/medium, Worker Luna/max, danger-full-access/never, capi own HOME `/home/capi` / CODEX_HOME `/home/capi/.codex` and config/auth ownership, GitHub wcyws, `sudo -n id -u` = 0. No secrets were output.
- Actual product baseline `5eedcdbd6efbd3a77470537a8d8a20bc10812ea0`; initial intake observed `787b3609` before Supervisor status/index changes. Frozen task bootstrap `2f8ed59a942ad12f9f097df5517c23257c8d9fa4`.
- One product branch `codex/pm06-c17-f02-stable-identities`. Worker detached commits `110104589d4ac6a5c92515b38048800cd10d461e`, `14ee1e46bcbfbacde0dc697cbc90fd8c29801079` integrated as `a09cf89d`, `e7959f21`.
- Code paths: `internal/xraymodel/compiler/inbounds.go`, `inbounds_test.go`, `inbounds_identity_test.go`, `inbounds_identity_integration_test.go`. PM owns this task, PM06 README, only C17-F02 in FUNCTION_CONTRACTS/active_function_ownership, and only stable identity mapping in CONFIG_FIELDS. No other schema, owner, call-edge, Agent, Bundle, migration or business deletion.

## Reference and actual validation

Decision: [formal Reviewer](https://github.com/wcyws/xui/issues/715#issuecomment-5651474691), used only for this bounded cross-PM contract.

PM and Worker directly read Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`: `app/dispatcher/default.go:155-181` (raw email statistics keys), `proxy/vless/validator.go:34-75` (per-inbound lower-email index/add/delete), `app/proxyman/command/command.go:55-64` (UserManager removal), `infra/conf/hysteria.go:33-64` (clients/users and Core email). Adopted persisted original identity and exact tag targeting; rejected generated prefixes/display identity, global case normalization and connection-termination claims. Reference files remain at `/tmp/xui-pm06-c17-f02/reference`; no manifest/version change.

Official binary downloaded from XTLS/Xray-core release v26.7.28, Xray-linux-64.zip; `/tmp/xui-pm06-c17-f02/core/xray version` reports `26.7.28 / 5ca6f4b / go1.26.5`. Binary SHA-256 independently confirmed: `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`.

`TestCompileInboundsStableIdentitiesFromSQLiteThroughPinnedXray` uses real Controller DB/migrations, PM04 client repository/bindings/Get and C09-F08 view, then typed VLESS/HY2 builders and this compiler. Only the unimplemented total-config assembly (API, direct outbound and routing) is fixture JSON; compiled inbounds are inserted unchanged. The same artifact passes official `xray run -test` and runs in a temporary Core. Returned CoreEmail and tags drive existing N06-F06 DisableVLESSClient → N04-F08 UserProvider. A/B target and controls authenticate before removal; A/B target new authentication fails afterwards, A/B controls and unselected-inbound target still authenticate. User-list checks agree. No hand-written replacement email/tag targets or external deployment.

PM requested and verified two corrections: reject same-client duplicate VLESS lower-email members as the actual Core does, and add B-inbound before/after authentication controls. Unreachable protocol guards, redundant copied slices and an unused new test parameter were removed; existing business/label fields remain.

## Independent PM acceptance

Accepted implementation head `e7959f2140d986280566f31232e625a863106429`; compiler subtree `42bdde4e27762277f0824fb98f9d3d8766e4ca89`. PM read the full implementation, adapted renderer tests and new identity/integration tests, confirmed exact Worker/PM compiler tree equality, and independently ran:

```sh
PATH=/home/capi/.local/go1.27.1/bin:$PATH \
XRAY_BINARY=/tmp/xui-pm06-c17-f02/core/xray \
go test -count=1 -v ./internal/xraymodel/...
git diff --check
/home/capi/.local/go1.27.1/bin/gofmt -l internal/xraymodel/compiler/inbounds*.go
```

All seven xraymodel packages passed; real pinned Core integration passed in 0.40s. No formatting/diff-check findings. Log: `/tmp/xui-pm06-c17-f02/pm-acceptance.log`. Worker additionally recorded passing compiler race/vet, repository tests/build and formatting checks; PM acceptance relies on the independent run above, not self-report. Final PR/merged compiler tree must match the accepted subtree; merge/branch/Worker archive and worktree reclamation evidence belongs to tracking #298 and PR #1212 closeout.

## Boundaries and downstream handoff

No workaround or in-scope debt. No production CompileNode caller, complete C17-F01, eligibility, N06-F05, Agent injection, Bundle/Apply, HY2 enforcement, existing-connection termination or system deployment is claimed.

- C17-F01 must compose and verify maps against final raw-patched JSON. PM10 C23-F09 must consume the same compiled artifact plus frozen view/qualification snapshot, not recompile or form a client×inbound cross-product.
- PM07/PM08 must bind artifact/revision/Bundle and confirm actual application before treating maps as trusted node targets. PM01 production Agent lifecycle remains separate.
- Reviewer noted stale PM10 #715 provider wording: C09-F08 view and collection policy already exist. PM10 owner updates its current; PM06 does not change other PM current files.
- Supervisor owns global Reviewer archive-index registration. PM06 README indexes this evidence; no historical file relocation is needed. Route/call-edge/module ownership remain unchanged. Shared `/work/xui`, prior worktrees/backups and all unapproved business are preserved.
