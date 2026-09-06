# PM05 shared outbound typed carrier correction

## Delivered contract

- Scope: corrected the existing C13-F05–F11 shared outbound carrier without adding a product Function or implementing C17-F03.
- GitHub: correction Issue [#1087](https://github.com/wcyws/xui/issues/1087), delivery PR [#1088](https://github.com/wcyws/xui/pull/1088), PM tracking [#22](https://github.com/wcyws/xui/issues/22), downstream [#1085](https://github.com/wcyws/xui/issues/1085) / [#1086](https://github.com/wcyws/xui/pull/1086).
- Accepted product head: `2929da5b0d5581ad8c271c5ef685f592c54c8f86`.
- `VLESSConfig` carries exact `Encryption` and `Flow`; missing encryption returns zero `OutboundIR` with the existing typed VLESS error, stable `vless.encryption` path/code context, no input-value disclosure, and no implicit `none`.
- `ResolvedOutbound` and `OutboundIR` carry the existing typed `advanced.SockoptConfig`, `advanced.XMUXConfig`, and `advanced.MuxConfig`. All C13-F05–F11 builders preserve these values; mutable Sockopt slices/pointers are deeply copied with nil-versus-empty state retained, while XMUX/Mux scalar values copy by value.
- Neutral IR serialization retains carriers under `sockopt`, `xmux`, and `mux`; the provider does not parse, infer, normalize, validate renderer-specific content, or render final Xray wrappers.
- Existing VLESS + RAW + REALITY relay validation remains unchanged.

## Evidence

- Data flow: caller/future C11-F04 → `ResolvedOutbound` typed carriers → C13-F05–F11 builder → typed `OutboundIR` → PM06/C17-F03 renderer after downstream integration.
- Changed product paths are limited to `internal/xraymodel/outbound/**`; no compiler, transport, security, advanced, core/catalog, C11-F04, deployment, HTTP/UI, dependency, or PM06 files changed.
- PM fixed-head review found and corrected neutral-carrier serialization loss. Fresh Standards review has no hard code finding; explicit per-builder mapping is retained as the smallest clear implementation. Fresh Spec review has no finding.
- PASS: `go test -count=1 ./internal/xraymodel/outbound/...`.
- PASS: `go test -count=1 ./internal/xraymodel/...`.
- PASS: `go vet ./internal/xraymodel/...`, gofmt, `git diff --check`, allowlist, and no-delete checks.
- Focused tests cover all seven builders, exact carrier propagation, neutral serialization, deep-copy/no-alias and nil/empty behavior, missing encryption, stable no-leak error context, and existing P0 VLESS behavior.
- No business code, fallback, alternate flow, degradation behavior, or historical compatibility was deleted. No authorized unfinished debt remains in this provider correction.

Downstream PM06 remains responsible for rebasing and consuming this accepted provider in C17-F03 and for independently proving the real compiler/final output.
