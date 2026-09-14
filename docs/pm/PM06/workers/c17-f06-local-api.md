# C17-F06 — Compile explicit local API fragments

PM06 / [Function #1215](https://github.com/wcyws/xui/issues/1215) / [product PR #1216](https://github.com/wcyws/xui/pull/1216) / [tracking #298](https://github.com/wcyws/xui/issues/298).

## Delivered contract

```go
func CompileLocalAPI(address string) (CompiledLocalAPI, error)
type CompiledLocalAPI struct {
    API map[string]any
    Inbound map[string]any
    Rule map[string]any
}
```

Explicit loopback host:port, without default: IPv4/IPv6 loopback or case-insensitive localhost, numeric port 1..65535. Address semantics match the existing Agent validator; localhost is rendered lower-case for official Xray inbound parsing. Missing/malformed/non-loopback address or invalid port returns a descriptive error and zero CompiledLocalAPI. String input is unchanged. No DNS, environment, DB, SSH or Core lifecycle operation.

API has internal tag `xui-api` and exactly StatsService/HandlerService. Inbound uses the supplied host/port, TCP dokodemo-door and the same tag; its settings.address is the loopback host. Rule matches inboundTag `[xui-api]` to outboundTag `xui-api`, type field. The same tag is valid in Xray's separate inbound/outbound namespaces. api.listen is omitted because this contract uses the routed inbound mode.

## Reference and choices

PM and Worker directly read official Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c`, stored under `/tmp/xui-pm06-c17-f06/reference`:

- `infra/conf/api.go`: StatsService and HandlerService registration.
- `infra/conf/xray.go`: explicit IP/localhost inbound listen semantics.
- `infra/conf/dokodemo.go`: TCP network and address configuration.
- `app/commander/commander.go`, `outbound.go`: without api.listen, Commander installs the API outbound and receives routed connections.
- `app/stats/command/command.go`: actual QueryStats/GetStats counter responses.
- `app/proxyman/command/command.go`: GetInboundUsers and AlterInbound user management.

Adopted the real routed API chain; rejected api.listen direct binding because it bypasses the required inbound/rule combination. No Logger/Reflection/extra services or user configuration options. Existing C17-F02 evidence is indexed by PM06 README and used only for actual compiler APIs/test helpers, not old Role instructions. No historical migration needed.

## Independent PM acceptance

PM read all added code/tests and the seven-path final diff. Requested and verified removal of redundant string/fragment assertions, an unused helper return, a one-line formatting wrapper and an unnecessary outbound conversion. These were new test simplifications; no existing business behavior was removed.

PM independently verified official release binary `/tmp/xui-pm06-c17-f02/core/xray`: version `26.7.28 / 5ca6f4b / go1.26.5`, SHA-256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`, then ran in assigned `6f98/xui`:

```sh
PATH=/home/capi/.local/go1.27.1/bin:$PATH \
XRAY_BINARY=/tmp/xui-pm06-c17-f02/core/xray \
go test -count=1 -v ./internal/xraymodel/compiler -run '^TestCompileLocalAPI'
/home/capi/.local/go1.27.1/bin/gofmt -l internal/xraymodel/compiler/local_api*.go
git diff --check
```

All targeted tests passed; formatting/diff checks were empty. Log `/tmp/xui-pm06-c17-f06/pm-acceptance.log`. Unit tests cover exact IPv4/IPv6/localhost fragments and invalid address zero products. The integration test verifies the official binary version/hash, then `xray run -test` and a temporary running Core.

The integration inserts this function's actual API/Inbound/Rule alongside actual CompileInbounds, CompileOutbounds, CompileMinimalRouting, CompilePolicyStats and RenderCanonicalJSON output. This focused test assembles the total configuration as a fixture; the production assembly is now C17-F01. API binds explicit `127.0.0.2:dynamic-port`; existing StatsProvider returns real `inbound>>>xui-api>>>traffic` counters with reset=false. HandlerService lists the single compiled VLESS user; existing UserProvider.RemoveVLESSUser removes it and the next list is empty. No replacement handwritten business JSON, fake API or previous three-inbound traffic matrix.

## Downstream and limitations

C17-F01 now reserves xui-api, prepends this rule, and checks required fragments/maps after raw patch using the caller's explicit APIAddress. PM17 supplies that address from its persisted Document; there is no default port. Current HTTP integration and remaining Agent configuration, qualification, Bundle/Apply and revision gaps are in [PM06 downstream handoff](../README.md#下游交接).

Real-Core validation used one temporary Linux process and one VLESS user, not a system deployment or established-connection termination test. IPv6/localhost are covered at fragment level; actual API invocation uses IPv4 127.0.0.2. Accepted compiler subtree was `751f07b1b6428c2887e4c0ab00b31793a26830ef`; detailed acceptance and merge evidence remain in PR #1216 / tracking #298.
