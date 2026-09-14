# C13-F10 — BuildHTTPOutboundIR

接口与当前消费见 [PM05 README](../README.md)。以下验证对应所列交付提交，本轮文档整理不重作产品验收。

Reference：Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`。

## Implementation evidence

- 已在 `internal/xraymodel/outbound/http.go` 新增 `HTTPConfig` 与 exported
  `BuildHTTPOutboundIR(outbound ResolvedOutbound) (OutboundIR, error)`，并在现有 caller-shaped
  `ResolvedOutbound`/`OutboundIR` 中加入 typed `HTTP` arm。数据流为 `ResolvedOutbound.HTTP` → 真实调用
  `ValidateOutboundCombination`（零 transport/FinalMask、显式 KindNone security）→ protocol/endpoint/auth 字段校验
  → typed single-server `OutboundIR.HTTP`；C11-F04 和 PM06 C17-F03 已接入。
- 采用 pinned Xray-core `infra/conf/http.go` 中 `HTTPClientConfig` 的单一 `Address`/`Port`、`Level`、
  `Username`/`Password` account 映射，以及 `proxy/http/config.proto` 中 `ClientConfig.server`、
  `ServerEndpoint` 与 typed `Account` 的 neutral 对应关系。拒绝 `Servers` 多 endpoint、`Headers`、
  `Email`、server-side `HTTPServerConfig`、client-side runtime 行为、raw user/compatibility aliases；
  不生成 Xray final JSON。
- 失败路径均返回 zero `OutboundIR` 与 `xray.outbound.http_invalid` typed no-leak error；地址仅接受非空且
  无首尾空白，端口限于 1–65535，认证要求 username/password 成对，`uint32` user level 原样保留。
  focused outbound tests、`go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、
  gofmt 与 `git diff --check` 在所列交付版本均通过。

## 交付验证证据

- Ready 时产品实现 commit 为 `3fb0d21f8eea913242e4160e7e1484d5ca02865a`，已推送当时唯一 branch
  `pm05/c13-f10-build-http-outbound-ir`；唯一产品 PR 为
  [#946](https://github.com/wcyws/xui/pull/946)，标题含 `[PM05][C13-F10]`，关联 #945 与 #22，并以该状态交由
  PM review/返修/验收/合并/收口；最终状态见下方 Lifecycle closeout。
- 实际 Worker 修改路径仅为 `internal/xraymodel/outbound/freedom.go`、`http.go`、`http_test.go`、
  `http_external_test.go` 与本 task；产品 allowlist 仅 `internal/xraymodel/outbound/**`，未修改
  `internal/xraymodel/ir`、validator、transport/security/advanced、renderer/compiler、go.mod 或其他
  Function。启动 baseline `07596b1…` 与 upstream `origin/main=ac6981e…` 的差异仅作 integrated baseline
  记录；merge 引入的 upstream/lifecycle docs 不属于本 Worker 产品实现 diff。
- 验证证据：`go test -count=1 ./internal/xraymodel/outbound/...`、
  `go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、gofmt、
  `git diff --check` 全部通过；覆盖完整映射、无认证、认证与 level、协议/validator/字段失败、zero output、
  no-leak、导出 caller seam、确定性与输入不变。

## Lifecycle closeout

- PM05 accepted fixed head `5322f20753329ccc3246236d0ec4dee89f358430` without rework；PM acceptance docs head
  `95bf038c1658b478ca0b4460ac69d9682a70b7a8`。PR #946 merged as
  `811de79b049d62116bd73910f9ebad17c2109c0e`；Function Issue #945 is CLOSED。
- PM 在 fixed head 现场复跑 focused/full xraymodel tests、xraymodel vet、gofmt、diff check，并核对完整 branch
  allowlist、PR metadata、调用链和 no-leak error；全部通过。merged main 再次通过同一最小验证。
