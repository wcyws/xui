# PM05 shared outbound typed carrier correction

## Frozen task

- GitHub: PM tracking [#22](https://github.com/wcyws/xui/issues/22), correction Issue [#1087](https://github.com/wcyws/xui/issues/1087), blocked consumer Issue [#1085](https://github.com/wcyws/xui/issues/1085) / PR [#1086](https://github.com/wcyws/xui/pull/1086).
- Scope: correct the existing shared carrier used by C13-F05–F11. This is not a new product Function and does not implement or duplicate C17-F03.
- Input/output: `ResolvedOutbound` carries existing typed outbound intent into each C13-F05–F11 builder; `OutboundIR` returns the same typed intent for the PM06 compiler.
- Required fields: `VLESSConfig` carries exact `Encryption` and `Flow`; `ResolvedOutbound` and `OutboundIR` carry existing typed `advanced.SockoptConfig`, `advanced.XMUXConfig`, and `advanced.MuxConfig`.
- Behavior: every C13-F05–F11 builder passes these carrier values through unchanged. Mutable nested values are deeply copied so neither input nor output aliases the other. The provider does not parse, infer, normalize, validate renderer-specific content, or render final Xray JSON.
- VLESS rule: missing `Encryption` returns zero `OutboundIR` and the existing typed VLESS build error with stable non-secret path/code context. Never default it to `none`. Keep the current VLESS + RAW + REALITY relay restriction unchanged.
- Errors: no error may include encryption/flow text, endpoint, UUID, password, key, or other sensitive input values.
- Data flow: caller / future C11-F04 -> `ResolvedOutbound` -> C13-F05–F11 builder -> typed `OutboundIR` -> PM06/C17-F03 renderers after the original PM06 chain rebases.

## Paths and boundaries

- Product paths allowed: `internal/xraymodel/outbound/**`.
- Documentation allowed: this file only. PM owns `docs/pm/PM05/README.md` and tracking updates.
- Forbidden: `internal/xraymodel/compiler/**`, `transport/**`, `security/**`, `advanced/**`; core/catalog; C11-F04; deployment; HTTP/UI; `go.mod`; `go.sum`; PM06 files and PR #1086.
- Do not add a product Function, duplicate compiler/renderer behavior, loosen combination validation, or introduce defaults, fallback, retry, speculative abstraction, or unrelated validation.
- Do not delete business code, fallback, alternate flow, degradation behavior, or historical compatibility. If deletion appears necessary, stop and report its current role, reason, and impact to PM for user approval.

## Minimal proof

- Focused tests cover exact Encryption/Flow and Sockopt/XMUX/Mux propagation through all C13-F05–F11 builders.
- Tests mutate returned nested carrier data and prove inputs remain unchanged, including nil-versus-empty slice/pointer behavior.
- Missing VLESS encryption returns zero output and typed stable no-leak error; existing endpoint/UUID and P0 VLESS+RAW+REALITY behavior remains intact.
- Existing P0 protocol builder tests remain green; do not expand into unrelated matrices.
- Run `go test -count=1 ./internal/xraymodel/outbound/...`, `go test -count=1 ./internal/xraymodel/...`, `go vet ./internal/xraymodel/...`, `test -z "$(gofmt -l internal/xraymodel/outbound)"`, `git diff --check`, and a baseline allowlist check.

## Reference and operating rules

- Pinned Reference: Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`; relevant established evidence is `infra/conf/vless.go`, `proxy/vless/outbound/config.proto`, and `proxy/vless/account.proto`. Preserve the one-endpoint/one-user/UUID carrier while adding the required outbound encryption/flow intent; do not copy final renderer/schema details into PM05.
- Start at `docs/README.md` and follow the unique Worker chain through this task. Fresh-check task/session identity, `gpt-5.6-luna` / `max`, current Linux user HOME/CODEX_HOME/auth/token, root capability, assigned cwd/worktree, branch/baseline, GitHub, catalog, code, and pinned Reference before editing.
- Work only in the App-assigned independent worktree. Do not enter, modify, reuse, or clean `/root/.codex/**`, `/work/xui`, the PM worktree, or another Role worktree. Do not switch Linux users or write a concrete account name into project docs.
- Maintain this task file with implementation and verification evidence. Report any contract/current conflict with exact paths and impact to PM; do not invent product behavior. Worker does not read, manage, or wait for Zcode; a possible candidate is reported only to PM.
- Ready handoff must include exact head, PR, changed paths, call/data-flow closure, commands/results, remaining debt/blocker, and confirmation that no forbidden path or deletion occurred. Worker does not merge, close Issues, archive itself, or start another task.

## Current lifecycle

- Baseline: `origin/main@35ea35938486becc6480b30cc9a197cd501a6856`.
- Branch: `pm05/outbound-typed-carrier-1087`.
- State: Ready handoff on the unique Worker branch; PR [#1088](https://github.com/wcyws/xui/pull/1088) is open and unmerged.
- Implementation head: `2929da5b0d5581ad8c271c5ef685f592c54c8f86`.
- Implementation: `ResolvedOutbound` and `OutboundIR` now carry typed `Sockopt`, `XMUX`, and `Mux`. Every
  C13-F05–F11 builder copies those carriers into the returned IR; `Sockopt` mutable slices/pointers are cloned while
  nil-versus-empty state is preserved, and XMUX/Mux scalar fields are copied by value. Carrier fields use neutral
  `sockopt`, `xmux`, and `mux` JSON keys for typed IR serialization; no final renderer alias or generated wrapper is
  emitted. VLESS now carries exact `Encryption` and `Flow` strings;
  missing encryption returns zero output with `CodeBuildVLESSOutbound`, `path=vless.encryption`, and stable validation
  code `outbound.vless_encryption_invalid`, without defaulting or exposing input values. Existing VLESS + RAW + REALITY
  restriction and all existing P0 validation behavior remain unchanged.
- Review correction: the fixed-head PM review identified that `json:"-"` dropped the required neutral carrier
  intent. This implementation restores `sockopt`, `xmux`, and `mux` serialization, adds exact byte-retention and
  no-rendered-wrapper coverage, and keeps final Xray rendering outside this provider.
- Call/data flow closed for this provider correction: caller/future C11-F04 -> `ResolvedOutbound` typed carriers ->
  C13-F05–F11 builder -> typed `OutboundIR` -> PM06/C17-F03 renderer after its original chain rebases. No compiler,
  renderer, transport, security, advanced, catalog, C11-F04, PM06, or PR #1086 files were changed.
- Changed implementation paths: `internal/xraymodel/outbound/advanced_clone.go`,
  `internal/xraymodel/outbound/advanced_carrier_test.go`, `blackhole.go`, `freedom.go`, `http.go`, `hysteria2.go`,
  `freedom_test.go`, `socks.go`, `vless.go`, `vless_external_test.go`, `vless_test.go`, and `wireguard.go`.
- Verification at implementation head: PASS `go test -count=1 ./internal/xraymodel/outbound/...`; PASS
  `go test -count=1 ./internal/xraymodel/...`; PASS `go vet ./internal/xraymodel/...`; PASS
  `test -z "$(gofmt -l internal/xraymodel/outbound)"`; PASS `git diff --check`. Baseline allowlist is limited to
  `internal/xraymodel/outbound/**` plus this task file; no business code, fallback, alternate flow, degradation, or
  historical compatibility code was deleted. Focused serialization coverage proves exact carrier retention under
  neutral keys and no generated final renderer alias.
- PR: [#1088](https://github.com/wcyws/xui/pull/1088), with the repaired implementation pushed at
  `2929da5b0d5581ad8c271c5ef685f592c54c8f86`; it contains `Closes #1087`, `Refs #22`, `Refs #1085`, and
  `Refs #1086`. This task evidence update is the only subsequent documentation commit; PM should use the final PR
  head and this file together for acceptance.
- Debt/blocker: none within PM05 provider correction. Downstream PM06/C17-F03 must rebase and consume this accepted
  carrier; that downstream work, merge, Issue closure, Worker archival, and worktree cleanup remain outside Worker scope.
- Zcode: not eligible because this provider correction is a mainline blocker. #291 remains reserved until real compiler/final output is accepted.
