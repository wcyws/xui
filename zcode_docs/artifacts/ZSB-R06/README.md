# ZSB-R06 final Xray JSON example corpus

Issue #291 (task class E, verification tier reinforced). This directory is an
inspectable corpus of final Xray configuration JSON produced by the REAL public
API of the accepted compiler source commit
`f5b411fcaac6a773c5fb7c35385f4c8d9bdacb20` (PR #1246, PM06 C17-F01):
`xraymodel.BuildNodeIR` followed by `compiler.CompileNode`. It is human-readable
evidence only — not a new test matrix, not a production provider or consumer,
and not a prerequisite for any Draft/UI/Push work.

All node values are explicit synthetic samples copied from the oracle fixture
`compileNodeFixtureWithTLS(_, false)` in
`internal/xraymodel/compiler/compile_node_test.go` at that commit. The
APIAddress `127.0.0.1:10085` and the business ports 11001/11002 are sample
inputs, never defaults or production settings.

## Files

| File | Content |
| --- | --- |
| `reproduce.go` | Small single-file `package main` program that builds the input, calls the real API chain, performs all checks, and writes the artifacts below. No framework, no product file touched. |
| `input.json` | The exact explicit input passed onward: the `NodeBuildInput` (neutral `Draft` + typed VLESS/HY2/Freedom carriers), `ClientStatIdentities`, `CoreType`, `TargetVersion`, `APIAddress`. |
| `unpatched.json` | `got.JSON` from `CompileNode` with `RawPatchPresent=false`. |
| `patched.json` | `got.JSON` from the same node with `RawPatchPresent=true` and patch `{"log":{"loglevel":"warning"}}`. |
| `mappings-and-trace.json` | Per variant (unpatched/patched): returned `ClientIdentities`, `InboundBindings`, `OutboundIdentities`, and `Trace` (RFC 6901 pointers into the final JSON). |
| `receipts.json` | Run timestamp, check results, both negative controls, and the pinned Xray config-test evidence. Only the timestamp varies between runs. |

## Input-to-final field walkthrough

- Protocol projection: one global client `compile-client` carries a VLESS UUID
  in the VLESS inbound's carrier identity and a Hysteria2 auth string in the HY2
  inbound's carrier identity. `BuildNodeIR` resolves each inbound against its
  own projected carrier catalog, and the final JSON shows the protocol-specific
  credential per inbound: `settings.clients[0].id` = the UUID under
  `/inbounds/2` (`compile-vless`, protocol `vless`), and
  `settings.clients[0].auth` = the HY2 auth under `/inbounds/1`
  (`compile-hy2`, Core protocol `hysteria`).
- Ports and listen addresses pass through the draft unchanged: 11001 (VLESS) and
  11002 (HY2) on `127.0.0.1`. Final inbound order is the normalized draft order
  (sorted by stable ID), so `compile-hy2` precedes `compile-vless`.
- Protocol config projection: the VLESS draft payload `{"decryption":"none"}`
  becomes `settings.decryption: "none"`; the HY2 payload `{"version":2}` becomes
  `settings.version: 2` plus `streamSettings.hysteriaSettings` with
  `version: 2` and `udpIdleTimeout: 60` from the typed transport carrier.
  The freedom outbound's `DomainStrategy: "UseIPv4"` becomes
  `settings.domainStrategy: "UseIPv4"`.
- Log patch effect: `patched.json` differs from `unpatched.json` only by the
  added top-level `"log": {"loglevel": "warning"}` member. Every managed
  identity, mapping, and trace pointer is unchanged by this legal patch.

## Stable client membership

There is exactly one global client ID, `compile-client`. The single
`ClientStatIdentity` maps it to the statistics email
`compile-client@example.test`, which `CompileNode` uses verbatim as the Core
user email in BOTH inbounds (the draft's `display-vless` / `display-hy2` labels
are informational only and never reach the final JSON). Consequently
`ClientIdentities` has exactly one entry and each `InboundBinding` lists the
same single member; the `Trace["client"]` map holds one pointer per bound
inbound (two total).

## Reserved API rule

`CompileNode` reserves the internal tag `xui-api`:

- The reserved `xui-api` dokodemo-door inbound listening on the explicit sample
  `APIAddress` `127.0.0.1:10085` is always the FIRST entry of
  `inbounds`, and the FIRST routing rule always loops `xui-api` traffic back to
  the `xui-api` outbound (tag `xui-api`, services StatsService/HandlerService).
- Business routing rules (each inbound to its `compile-direct` default
  outbound) follow after the API rule.
- A raw patch may not overwrite the API fragment, the reserved inbound, or the
  first rule; such patches fail closed with a zero artifact. The committed
  log-level patch does not touch any of them.

## What the identity maps intentionally exclude

The returned maps describe only model objects that the compiler can locate
uniquely in the final JSON:

- The internal `xui-api` inbound/outbound/API fragment have no model ID and
  never appear in `InboundBindings`, `OutboundIdentities`, `ClientIdentities`,
  or `Trace`.
- Raw-only objects introduced only by a raw patch have no model stable ID, so no
  mapping is invented for them (the committed corpus patch adds none — its only
  effect is the `log` member).

## TLS is an empty test sample

The HY2 carrier's security arm is the fixture's EMPTY `TLSSettings{}`
(`allowInsecure` remains false), rendered as `streamSettings.tlsSettings: {}`
with `security: "tls"`. This proves the security-kind projection only; it is NOT
a production certificate setup and makes no claim about real certificates,
private keys, or SNI.

## Reproducing exactly

1. Check out the accepted source commit detached:
   `git checkout f5b411fcaac6a773c5fb7c35385f4c8d9bdacb20`
2. Copy exactly this directory into that checkout as
   `zcode_docs/artifacts/ZSB-R06/` (no product file is modified; the copied
   directory is untracked).
3. Run the program (Go 1.25.0 was used for the committed artifacts;
   `GOTOOLCHAIN=local` with an isolated `GOPATH`/`GOCACHE` is fine):

   ```
   ZSB_R06_XRAY=/path/to/xray go run ./zcode_docs/artifacts/ZSB-R06
   ```

   `ZSB_R06_XRAY` must point at the official pinned Core. Artifacts are written
   next to `reproduce.go` (resolved via `runtime.Caller`, so the working
   directory does not matter). The program exits non-zero on any failed check.
4. Pinned Core: official Xray `v26.7.28`, revision `5ca6f4b`, Linux amd64.
   Binary SHA256
   `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`;
   release zip `Xray-linux-64.zip` SHA256
   `8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40`.
   The program verifies the version string and binary hash itself, runs
   `xray run -test -c` on both generated final JSON files, and records command,
   exit status, and output in `receipts.json`.

## Verified invariants (see receipts.json)

- `BuildNodeIR` validation is valid; both compiles succeed.
- Determinism: a second in-process run yields byte-identical canonical JSON and
  deep-equal identity maps and trace.
- Every returned trace pointer resolves (RFC 6901) into the final JSON with the
  expected tag/protocol/port, client email, and projected credential; the
  returned mappings equal the actual selected member set.
- Negative control 1: `RawPatchPresent=true` with `RawPatch=nil` fails with
  error `compiler.ApplyRawPatch: xray.compiler.raw_patch_invalid: final
  configuration must be a JSON object (path=/)` and returns the zero
  `CompiledNode`.
- Negative control 2: rotating the HY2 auth input to
  `compile-hy2-rotated-auth` projects the new value into the final JSON and the
  old value disappears (the corpus cannot be hardcoded).
- `xray run -test -c` exits 0 on both `unpatched.json` and `patched.json`
  ("Configuration OK."). This is a configuration test only — it is NOT an
  Apply/Push/Stats-RPC/enforcement success claim.
