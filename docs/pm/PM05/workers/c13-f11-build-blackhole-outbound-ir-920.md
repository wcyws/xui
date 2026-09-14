# C13-F11 — BuildBlackholeOutboundIR

接口与当前消费见 [PM05 README](../README.md)。以下验证对应所列交付提交，本轮文档整理不重作产品验收。

## Blackhole surface 与错误边界

pinned Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 仅支持 response type `none` 与
`http`。实现显式 typed response，二者均稳定映射；未知或空 response 直接返回零值 `OutboundIR` 与稳定
typed error/context。不要把 Reference 的 absent response 当作本产品输入 fallback，不增加 Raw passthrough、
默认替换、无需求抽象或完整 renderer validation。合法但非 Blackhole protocol 同样返回零值输出与 protocol
错误。构建不得修改输入，重复构建和序列化必须确定。

## Implementation（2026-08-30）

- 实现 commit：`c3af218c5672082d3fdab9e514e1fae6c9f23486`。
- 在 `internal/xraymodel/outbound/blackhole.go` 新增 PM05-owned `BlackholeConfig`、typed
  `BlackholeResponse`/`BlackholeResponseType`、显式 `none`/`http` 常量和
  `BuildBlackholeOutboundIR`。`internal/xraymodel/outbound/freedom.go` 仅增加共享
  `ResolvedOutbound.Blackhole` 输入 arm 与可选 `OutboundIR.Blackhole` 输出 arm；Freedom builder 的既有
  JSON 形状保持不变。
- Builder 真实调用 `ValidateOutboundCombination`，传入 `ProtocolBlackhole`、字面零值
  `transport.Config{}`、语义 None `security.SecurityConfig{Kind: security.KindNone}` 和空
  `advanced.FinalMaskConfig{}`；随后要求输入 protocol 为 Blackhole 且 response type 显式为 `none` 或
  `http`。非法/空 response 与 protocol mismatch 均返回零值 `OutboundIR` 和
  `xray.outbound.blackhole_invalid` typed error/context。
- 输出保留 `ID`、`Tag`、`Protocol`、`SendThrough`、`DependencyOutboundID`，只复制 typed Blackhole arm；不
  修改输入、不引入 Raw passthrough、不执行 renderer 或 PM06 nested validation。
- 产品改动仅为 `internal/xraymodel/outbound/freedom.go`、`blackhole.go`、`blackhole_test.go`；Reference
  checkout 为 ignored 工作文件，不进入产品提交。

## Reference evidence（2026-08-30）

- manifest：`docs/catalog/reference_manifest.yaml` 的 `xray-core` 条目；实际 checkout
  `reference_projects/Xray-core` detached at `v26.7.28` commit
  `5ca6f4b7d4dc20a881d4330e498892697627ec0c`。
- 实际查看 `infra/conf/blackhole.go`：`Config.Response` 使用 JSON typed message loader，注册项只有
  `none` 与 `http`；采用显式两值映射，拒绝把 `Response == nil` 的 Reference 行为作为产品 fallback。
- 实际查看 `proxy/blackhole/config.proto`：wire `Config.response` 为 typed `response` message，
  `NoneResponse` 与 `HTTPResponse` 均为空 message；采用 typed response arm，不暴露 Raw passthrough。
- 实际查看 `infra/conf/blackhole_test.go`：`{"response":{"type":"http"}}` 映射到
  `HTTPResponse` typed message，`{}` 映射到 Reference zero config。采用前者的显式 none/http 事实；拒绝后者
  作为本产品输入，并拒绝未知 response、完整 Xray renderer/schema validation 与其他协议行为。

## Verification（2026-08-30）

- `go test -count=1 ./internal/xraymodel/outbound/...`：PASS。
- `go test -count=1 ./internal/xraymodel/...`：PASS（advanced/compiler/inbound/ir/outbound/security/transport）。
- `go vet ./internal/xraymodel/...`：PASS。
- `test -z "$(gofmt -l internal/xraymodel/outbound)"`：PASS。
- `git diff --check` 与 staged diff check：PASS。
- Worker 相对 PM 授权 head `deffe02d739153dd7cda8dca337b2481b83f4aa5` 的修改路径仅为上述 outbound 三个文件与本
  task 文档；相对 Supervisor baseline 的额外 PM README/启动验收文档变化均来自 PM lifecycle 提交，未由 Worker 修改。

## PM fixed-head acceptance

- PM 在 exact Ready head `d987d2bed8f58551210d111609915833fb2f7fa3`（实现 commit
  `c3af218c5672082d3fdab9e514e1fae6c9f23486`）核对完整 diff 与 allowlist：Worker 产品修改仅
  `internal/xraymodel/outbound/blackhole.go`、`blackhole_test.go`、`freedom.go`，文档仅本 task；其余 PM
  README/archive/index 变化来自 lifecycle 提交。未修改 IR、transport、security、advanced、compiler、
  `go.mod` 或其他 Function。
- `ResolvedOutbound` → `BuildBlackholeOutboundIR` → C13-F12 `ValidateOutboundCombination` 调用链完整；传入
  `ProtocolBlackhole`、zero transport、semantic None security、empty FinalMask。输出保留 neutral identity 并
  映射显式 `none`/`http` typed response；非法/空 response 与 protocol mismatch 返回零值输出和稳定 typed
  error。既有 Freedom builder 与序列化测试保持通过。
- PM 现场通过 `go test -count=1 ./internal/xraymodel/outbound/...`、
  `go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、gofmt、full-branch diff check 与
  Worker allowlist check；PR #921 head 精确一致且 mergeable/CLEAN。Reference 记录与 pinned source 一致，
  技术债/blocker none。

## Lifecycle closeout

- 唯一产品 PR #921 已以 merge commit `f88bcb5350213ada92b87147ff850e88e3568122` 合入 `main`；Function
  Issue #920 已关闭。final PR head `4d0799ec29c2c66c195683331cdd022fc936b52f`，Worker Ready head
  `d987d2bed8f58551210d111609915833fb2f7fa3`，实现 commit
  `c3af218c5672082d3fdab9e514e1fae6c9f23486`。
- merged-main 上 outbound/full xraymodel tests、xraymodel vet、gofmt 与 baseline diff check 全部通过。

- PM docs-only lifecycle closeout 由 PR #922 持久化，不属于第二个产品实现分支/PR。
