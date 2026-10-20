# C17-F02 — Stable identities in actual inbound compilation

PM06 / [Function #1211](https://github.com/wcyws/xui/issues/1211) / [product PR #1212](https://github.com/wcyws/xui/pull/1212) / [tracking #298](https://github.com/wcyws/xui/issues/298).

## Current contract

```go
func CompileInbounds(inputs []inbound.InboundIR, identities []ClientStatIdentity) (CompiledInbounds, error)
// ClientStatIdentity{ClientID, XrayUserStatIdentity}
// CompiledInbounds{JSON []map[string]any, ClientIdentities []ClientIdentity,
//                  ServiceIdentities []ServiceIdentity, InboundBindings []InboundBinding}
// ClientIdentity{ClientID, CoreEmail}
// ServiceIdentity{ServiceID, LinkID, Version, CoreEmail}
// InboundBinding{InboundID, Tag, Protocol, ClientIDs, ServiceIDs}
```

The two-argument CompileInbounds signature is unchanged. For ordinary clients, PM17 projects protocol credentials and statistics identities from full PM04 records read with the Draft and bindings in one transaction; C09-F08 remains a separate credential-free read view. The compiler joins exact ClientIR.ID with ClientStatIdentity, copies slices, renders the original statistics identity as Core email, and preserves labels/credentials. Ordinary ClientIdentities/ClientIDs contain only GlobalClients.

For [normal Relay #2143](../../PM11/workers/normal-reality-relay.md), the same supplied-tx reader first verifies the saved link and both owned ends. BuildNodeIR then supplies a separate typed VLESS RAW REALITY service member with ServiceID/RelayLinkID/RelayVersion and its own authentication/stat identity. CompileInbounds produces ServiceIdentities and InboundBinding.ServiceIDs from that member; a UUID, UI field or tag prefix alone cannot supply it. JSON, both distinct identity maps and actual members/tags/Core protocols come from one compilation. Ordinary wire protocols remain `vless` and `hysteria`; the service branch supports only VLESS RAW REALITY.

Missing required identity/tag, contradictory mappings, ordinary/service stat-key collisions, renderer failure, and repeated lower-email members within one VLESS inbound return a zero CompiledInbounds. Case-folding is not a global identity convention. Duplicate identical ordinary identity-table rows may deduplicate. There is no identity generation, fallback, parallel managed API, DB or SSH operation.

[#1865 Hysteria2 inbound masquerade](hysteria-inbound-masquerade.md) extends the original typed Hysteria settings with eight optional fields. This compiler consumes the complete C14-F08 result directly; authentication remains the original PM04 identity/Binding projection into `settings.clients`. Scalar pointers and headers do not alias source Draft data or another rendering. The real Save/same-DB reopen/Compile path retains all eight fields, identity maps and Trace; PM independently verified the original browser Push, actual HTTP/3 responses and valid/invalid identity tunnels. Evidence and prepared runtime boundaries are in [the task acceptance](hysteria-inbound-masquerade.md#pm-独立验收与交付).

## Reference and actual validation

Decision: [formal Reviewer](https://github.com/wcyws/xui/issues/715#issuecomment-5651474691), used only for this bounded cross-PM contract.

PM and Worker directly read Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`: `app/dispatcher/default.go:155-181` (raw email statistics keys), `proxy/vless/validator.go:34-75` (per-inbound lower-email index/add/delete), `app/proxyman/command/command.go:55-64` (UserManager removal), `infra/conf/hysteria.go:33-64` (clients/users and Core email). Adopted persisted original identity and exact tag targeting; rejected generated prefixes/display identity, global case normalization and connection-termination claims. Reference files remain at `/tmp/xui-pm06-c17-f02/reference`; no manifest/version change.

Official binary downloaded from XTLS/Xray-core release v26.7.28, Xray-linux-64.zip; `/tmp/xui-pm06-c17-f02/core/xray version` reports `26.7.28 / 5ca6f4b / go1.26.5`. Binary SHA-256 independently confirmed: `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`.

`TestCompileInboundsStableIdentitiesFromSQLiteThroughPinnedXray` uses real Controller DB/migrations, PM04 client repository/bindings/Get and C09-F08 view, then typed VLESS/HY2 builders and this compiler. In this focused test, total-config assembly (API, direct outbound and routing) is fixture JSON; compiled inbounds are inserted unchanged. The same artifact passes official `xray run -test` and runs in a temporary Core. Returned CoreEmail and tags drive existing N06-F06 DisableVLESSClient → N04-F08 UserProvider. A/B target and controls authenticate before removal; A/B target new authentication fails afterwards, A/B controls and unselected-inbound target still authenticate. User-list checks agree. No hand-written replacement email/tag targets or external deployment.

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

All seven xraymodel packages passed; real pinned Core integration passed in 0.40s. No formatting/diff-check findings. Log: `/tmp/xui-pm06-c17-f02/pm-acceptance.log`. Worker additionally recorded passing compiler race/vet, repository tests/build and formatting checks; PM acceptance relies on the independent run above, not self-report. Merge evidence remains in tracking #298 / PR #1212.

## Downstream boundary

C17-F01 consumes this result and checks ordinary/service identity maps against final raw-patched JSON. CompileNode additionally carries source RelayOutbounds from the same trusted NodeIR; that source association is not an extra CompileInbounds argument or output. PM17 Preview/Frozen use the same artifact, and immutable revisions retain it. PM10 consumes ordinary identities for B qualification and ServiceIdentities/ServiceIDs/RelayOutbounds for the strict nine-field full policy; services inherit Node/inbound A only. No recompilation or client×inbound cross-product is allowed. Current integration and proof boundaries are in [PM06 downstream handoff](../README.md#下游交接) and the Relay task. The fixed #1211 acceptance below predates the service extension and does not prove Relay runtime, established-connection termination or HY2 enforcement.

## Earlier renderer evidence

The first renderer delivery [#1074](https://github.com/wcyws/xui/pull/1074) accepted `2f3f174cd42375c356c297d5ba018c043ab60b23`, merged as `0f8e1fcc0ed707e63cdce5416b20fbbe743c7d08`. Its tests prove VLESS/Hysteria2 field mapping, inbound/client order, reachable renderer errors, input/output isolation and nil partial JSON. Commands `go test -count=1 ./internal/xraymodel/compiler`, `go test -count=1 ./internal/xraymodel/...`, compiler vet, gofmt and diff-check passed at that delivery. The current interface keeps the same two arguments; the current result shape is defined at the top, while these commands remain evidence for their recorded historical versions.

Protocol fields belong in settings; transport/security, Sockopt and FinalMask belong in streamSettings; XMUX belongs only in XHTTP settings. RenderVLESSEncryption has no input-driven side failure when called with the fixed inbound side; invalid UUID is checked separately.
