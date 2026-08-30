# C12-F08 — ValidateInboundCombination

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：实现单 Function `C12-F08 ValidateInboundCombination(inbound)`。

目标：接收 PM05-owned inbound aggregate，其中包含 P0 protocol 与 PM06 已合入的 typed
`transport.Config` / `security.SecurityConfig`；返回确定性、non-nil `ValidationReport`。只验证
protocol/transport/security 兼容性，不修改输入，不静默替换、降级或补选用户配置，不返回 partial corrected
config。

输入/输出与调用接口：在 `internal/xraymodel/inbound` 定义最小 inbound aggregate 与 validator。协议复用
`ir.ProtocolKind`；transport/security 复用 PM06 typed public types。无效组合用最小稳定 code 和精确字段 path；
合法输入必须 `Valid=true` 且 `Findings` 为 non-nil empty slice。未来直接调用方是 C12-F09/F10，但本任务不
实现或伪装调用方。

冻结兼容矩阵：

- VLESS + RAW/XHTTP/WS/gRPC + None/TLS 合法；
- VLESS + RAW/XHTTP/gRPC + REALITY 合法，VLESS + WS + REALITY 非法；
- Hysteria2 仅 Hysteria transport + TLS 合法；
- 其他 protocol 非法；矩阵外 transport/security 组合均报告 finding，不修正输入。

依据：current product 要求 P0 inbound 仅 VLESS/Hysteria2；source spec
`XPanel_PRODUCT_FUNCTIONAL_SPEC_v2.0.md` 的 9.1 规定 VLESS transport 为 RAW/XHTTP/WS/gRPC、security 为
None/TLS/REALITY，Hysteria2 固定 Hysteria transport，且 `hysteria2_tls` preset 明确 TLS；精确 Reference
`XTLS/Xray-core@c1958dba04ba065cd82a05b65bfe877e2323f0cc` 的
`infra/conf/transport_internet.go` 明确 REALITY 只支持 RAW、XHTTP 与 gRPC。采用这些兼容事实；不采用
Reference 的额外协议、字段、渲染或默认行为。

允许产品路径：`internal/xraymodel/inbound/**`。允许 Worker 文档路径：
`docs/pm/PM05/workers/**`。不得修改 PM06、catalog、其他 PM current、Supervisor global current、C12-F09/F10、
C13、C11-F04、compiler、raw patch、identity maps、C23-F09 或 N05-F01。

最小证明：VLESS 合法组合；Hysteria2 合法/非法组合；unsupported protocol；稳定 findings 顺序；合法输入
non-nil empty findings；输入不变；按需要运行 focused test/race/vet/build、gofmt 与 diff/path check。

错误/行为边界：结构校验限于组合兼容性，不重复 PM06 transport/security 包内部 settings-arm/value validation；
不新增 retry、fallback、通用 schema/registry、compiler orchestration 或无需求防御。不得删除业务代码、
fallback、兼容、备用或降级逻辑；确需删除必须停止并报告 PM。

GitHub：PM tracking #22；Function Issue #860；唯一 branch
`pm05/c12-f08-validate-inbound-combination`；产品 PR 待创建。

文档整理：本文件保存 Worker current/实现证据；Worker 在 Ready handoff 前更新本文件。PM 负责 PM05 README、
tracking #22、archive/index、PR 合并与 lifecycle 收口。发现 current/code/Reference 冲突或会改变业务行为的
歧义时停止并向 PM 返回精确选项，PM 再报 Supervisor，不自行发明。

上下文：严格从 `docs/README.md` 唯一启动链进入 Worker route，只展开本文件、C12-F08 catalog/source、
PM06 C15-F01 public API、上述一个精确 Reference 与直接相关代码/测试；旧提示仅作线索。使用创建流程分配的
cwd/worktree、当前 `capi` 用户自己的 HOME/CODEX_HOME/认证/token 与完全访问；不得进入共享 `/work/xui`、
其他 Role worktree或管理 Zcode 对象。

## Worker preflight / handoff

- Session：`01a05075-7c3c-7fb0-8fad-52af3bdc8986`（正式独立 Worker）。
- 模型/reasoning：`gpt-5.6-luna` / `max`；状态 active。
- 用户/环境：`capi`，uid/gid `1002/0`，HOME `/home/capi`，CODEX_HOME `/home/capi/.codex`；
  danger-full-access、approval never、sudo root capability 与 GitHub auth/token 可用性已验证。
- cwd/worktree：`/home/capi/.codex/worktrees/bfb3/xui`。不得进入共享 `/work/xui` 或其他 Role worktree。
- baseline/origin main：`70105b0c68289912c20014f907b6dcd7106a03df`；preflight head
  `4c9bc2f3f88e5eb1e1f129e2b883408b808e40ed`；branch
  `pm05/c12-f08-validate-inbound-combination`，tracking `origin/...`，clean，ahead/behind `0/0`。
- GitHub：#22/#860 OPEN；#857 CLOSED；#858/#859 MERGED。初始 detached materialization 已由同一 Worker
  附着到唯一 branch，未创建第二 Worker。
- 实现/验证/PR：已完成；commit `14391f7` 已推送到唯一 branch；普通产品 PR `#861` 已创建并关联 `#860`、`#22`，等待 PM 验收。

## 实现证据

- 新增 `internal/xraymodel/inbound/inbound.go`：定义 PM05-owned `Config` aggregate，字段复用
  `ir.ProtocolKind`、`transport.Config` 与 `security.SecurityConfig`；`ValidateInboundCombination` 返回
  现有 `ir.ValidationReport`，始终创建 non-nil `Findings`，只读取 protocol/transport/security kind。
- 冻结矩阵已实现：VLESS 接受 RAW/XHTTP/WS/gRPC 与 None/TLS；REALITY 仅接受 RAW/XHTTP/gRPC；WS+REALITY
  返回组合 finding；Hysteria2 仅接受 Hysteria+TLS；其他 protocol 返回 unsupported finding。所有 finding 使用稳定
  code 与字段 path，按固定 protocol→transport→security/组合顺序输出；不修正或修改输入。
- 未调用或重复 `transport.ValidateTransport` / `security` 内部 settings/value 校验；不检查 settings arm，避免扩大
  C12-F08 结构边界。
- 新增 `internal/xraymodel/inbound/inbound_test.go`，覆盖 VLESS 全部合法矩阵、WS+REALITY、Hysteria2 合法/非法、
  unsupported protocol、stable findings order、合法 non-nil empty findings、输入不变与 nested settings 不重复校验。

## Reference 与范围证据

- 采用 current source spec `docs/source/planning_v2.0/XPanel_PRODUCT_FUNCTIONAL_SPEC_v2.0.md` 的 C12 入站约束与
  `hysteria2_tls` preset，以及精确 Reference `XTLS/Xray-core@c1958dba04ba065cd82a05b65bfe877e2323f0cc` 的
  `infra/conf/transport_internet.go`：REALITY 只接受 RAW、XHTTP、gRPC。
- 明确拒绝 Reference 中额外 transport/protocol、渲染、settings/value 校验、默认替换、错误副作用与 legacy 行为；
  本 Function 只实现冻结的 protocol/transport/security 兼容矩阵。
- Out-of-scope：C12-F09/F10、C13、C11-F04、compiler、raw patch、identity maps、C23-F09、N05-F01、PM06、
  transport/security 内部 validator、fallback/兼容/降级逻辑删除；未修改这些范围。

## 验证证据

- `go test ./internal/xraymodel/inbound ./internal/xraymodel/ir ./internal/xraymodel/transport ./internal/xraymodel/security`：通过。
- `go test -race ./internal/xraymodel/inbound`：通过。
- `go vet ./internal/xraymodel/inbound`、`go build ./internal/xraymodel/inbound`：通过。
- `gofmt -l internal/xraymodel/inbound`、`git diff --check`：无输出；当前未跟踪修改仅位于允许的 inbound 路径与本 Worker task。

## Ready handoff

- 产品 PR：[#861](https://github.com/wcyws/xui/pull/861)，base `main`，head
  `pm05/c12-f08-validate-inbound-combination`，当前 OPEN；正文已明确 `Closes #860`、`Refs #22`、Reference
  采用/拒绝与 out-of-scope。
- 提交：`14391f7`（`[PM05][C12-F08] validate inbound combinations`），已 push；实现仅触及
  `internal/xraymodel/inbound/**` 与本 Worker task。
- 当前 Worker handoff 状态：Ready，等待 PM review/acceptance；不启动 C12-F09/F10 或其他 Function，不执行合并。

## PM fixed-head acceptance

- PM 核对 Worker Ready head `725eff8356a720e51016d5b1ebe0ea0d1caed3b6`：Worker commit allowlist 仅含
  `internal/xraymodel/inbound/**` 与本任务文件；完整 PR 额外仅含 PM-owned README/archive/index 启动整理。
- `Config` 数据流只读复用 `ir.ProtocolKind`、`transport.Config` 与 `security.SecurityConfig`；validator 只
  返回现有 `ir.ValidationReport`，无 corrected config、输入 mutation、fallback 或 silent downgrade。
- PM 现场复跑 focused packages、inbound race/vet/build、gofmt 与 diff check 全部通过；PR #861 为
  CLEAN/MERGEABLE。错误 code/path、deterministic order、合法 non-nil empty findings 与冻结矩阵通过验收。
- 未删除业务、fallback、兼容、备用或降级逻辑；未扩张到 C12-F09/F10 或其他排除范围。允许合并原 PR。

## Lifecycle closeout

- 产品 PR #861 已以 merge commit `d3e16098916582b0d68bc98cb5c48c9963d6ca36` 合入 `main`；Function Issue
  #860 已关闭。
- final PR head `f9284b20e184aeab82f4a6c652e2d59a62d96024`；产品实现 commit
  `14391f70246766a913b345503c61b94b3771ad89`。
- Worker Session `01a05075-7c3c-7fb0-8fad-52af3bdc8986` 已归档。Worker 最终确认 worktree clean、无未推送
  commit；PM 已回收 `/home/capi/.codex/worktrees/bfb3/xui`、本地 branch 与远端产品 branch。
- C12-F08 完成只解除 C12-F09/F10 的共同 validator blocker；不直接解除 C17-F02、完整 NodeIR、C17-F01、
  C23-F09 或 N05-F01，不启动下一 Function。
