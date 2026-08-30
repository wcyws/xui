# PM06 — Xray Stream, Security & Compiler

- 建议波次：Wave 2
- 范围规模：37 个 Function ID / 108 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

实现 Transport、Security、Advanced Stream、最终 Compiler、JSON、Diff 和配置测试输入。

## 边界

**负责：**
- `internal/xraymodel/transport`
- `internal/xraymodel/security`
- `internal/xraymodel/advanced`
- `internal/xraymodel/compiler`

**不负责：**
- 节点部署和进程控制
- 业务 Draft 持久化
- Web 表单

## 输入与交付

**主要输入：**
- PM05 Xray IR

**主要交付：**
- 实现 Transport、Security、Advanced Stream、最终 Compiler、JSON、Diff 和配置测试输入。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Transport** — C14-F01, C14-F02, C14-F03, C14-F04, C14-F05, C14-F06, C14-F07, C14-F08, C14-F09
2. **Security** — C15-F01, C15-F02, C15-F03, C15-F04, C15-F05, C15-F06, C15-F07, C15-F08
3. **Advanced Stream/Sockopt** — C16-F01, C16-F02, C16-F03, C16-F04, C16-F05, C16-F06, C16-F07, C16-F08, C16-F09, C16-F10
4. **Compiler、JSON、Diff 与校验结果** — C17-F01, C17-F02, C17-F03, C17-F04, C17-F05, C17-F06, C17-F07, C17-F08, C17-F09, C17-F10

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C14 | 9 | C14-F01, C14-F02, C14-F03, C14-F04, C14-F05, C14-F06, C14-F07, C14-F08, C14-F09 |
| C15 | 8 | C15-F01, C15-F02, C15-F03, C15-F04, C15-F05, C15-F06, C15-F07, C15-F08 |
| C16 | 10 | C16-F01, C16-F02, C16-F03, C16-F04, C16-F05, C16-F06, C16-F07, C16-F08, C16-F09, C16-F10 |
| C17 | 10 | C17-F01, C17-F02, C17-F03, C17-F04, C17-F05, C17-F06, C17-F07, C17-F08, C17-F09, C17-F10 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM05 Xray IR

**主要调用方：** PM17(2), PM07(1)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Transport/Security/Compiler | `XTLS/Xray-core` | 权威配置语义 |
| 表单与 round-trip | `MHSanaei/3x-ui` | 观察现代字段呈现 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 当前起步

下一条只启动 `C17-F08 RenderCanonicalJSON(config)` 单 Function。它是无 direct callee 的 2-point leaf，为
C17-F01 raw-patch 后 final JSON 与 identity maps 一致性提供稳定 render 边界，但其完成不代表 compiler maps、
C17-F01、C23-F09 或 N05-F01 可用。合同与顺序见
[`REVIEW_2026-08-30_C17_COMPILER_IDENTITY_MAP_PROVIDER.md`](../../core/REVIEW_2026-08-30_C17_COMPILER_IDENTITY_MAP_PROVIDER.md)。

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：PM06 空闲；旧 PM/Worker 已结束，不恢复。下一条由 Supervisor 创建新的 root 正式 PM06 Session，
  只派发 C17-F08。
- 当前任务：无；PM tracking [#298](https://github.com/wcyws/xui/issues/298) 保持 OPEN；Active Worker：无。
- fresh baseline：`origin/main@60ccdbf7688e1a5599332f68ed412337025f0a9d`。当前没有
  `internal/xraymodel/compiler` package；PM05 C11-F04 完整 NodeIR 仍等待 C12/C13 builders，不能启动 C17-F01
  并把整个 compiler 塞进一个 Worker。
- compiler identity 合同：C17-F01 `CompiledNode.AppliedIdentities` 是 client/inbound/outbound maps 唯一 provider；
  maps 在 raw patch 后基于同一 final tree/provenance 生成，与最终 Xray JSON 原子一致。C17-F02/F03/F08/F09
  均不是完整 maps provider；active edge 为 `C23-F09 → C17-F01`。
- 当前 blocker：C17-F08 完成后仍缺 C11-F04/C12/C13 实际 input/builders 与其余 C17 compiler leaves；
  C17-F01、C23-F09、N05-F01 均不可声称可用。后续每次只选择一个既有 Function，不新增 cache/retry/fallback、
  第二套 map store 或一次性 compiler 实现。
- 已完成能力：C14-F01 constructor、C14-F03 validation 与 C15-F06 REALITY short ID generator 已在 main；
  旧 lifecycle 证据如下，但不作为 current Session/branch/main 恢复入口。
- Reference：本阶段 Review 未新增或读取 Reference；只有后续具体 Xray config 字段语义在 current 文档和代码
  仍不足时，才按本 README 的 Reference 提示精确查看。

## 已完成历史证据（不作为 current 恢复入口）

- 状态：C14-F01、C14-F03 与 C15-F06 已合入 `main`；PM06 当前空闲，本 closeout 不启动下一 Function
- 当前任务：无；PM tracking [#298](https://github.com/wcyws/xui/issues/298) 保持开放，C14-F03 Function Issue [#337](https://github.com/wcyws/xui/issues/337) 已关闭/completed，C15-F06 Function Issue [#305](https://github.com/wcyws/xui/issues/305) 已关闭
- PM Session：`019ffb7b-b057-7e43-bd17-9e9e55610e5b`
- 当前 main / closeout 分支：`main == origin/main@f9a5faadc7c6e7af7a82b81236831d7405444a7c`；`codex/pm06-c14-f03-closeout`
- Active Worker：无；C14-F03 Worker Session `019ffb7e-8ebc-7b43-9147-f08f952d32ee`（`gpt-5.6-luna` / `max`）已归档，clean/ancestor checks 通过，独立 worktree `/home/wcyws/.codex/worktrees/ca0f/xui` 与本地/远端 Worker 分支已安全回收
- Worker startup acceptance：`status=active`（independently visible/resumable）；`uid=1001(wcyws)`；`HOME=/home/wcyws`；`CODEX_HOME=/home/wcyws/.codex`；`filesystem=unrestricted`；`sandbox=danger-full-access`；`approval=never`；`access=full`；`cwd=/home/wcyws/.codex/worktrees/ca0f/xui`；GitHub `account=wcyws active`、HTTPS、`gist/read:org/repo`。
- C14-F03 交接：provider 为 package-owned C14-F01 `Kind` / `Config` 与 Raw/XHTTP/WS/GRPC/Hysteria arms/defaults；唯一 direct callers 为 C14-F04..F08，direct callee none；纯内存稳定 `ValidationReport`，不调用 IR/renderer/外部状态。
- C14-F03 terminal PM fixed-head review：在 head `8dc8b40515414cf511d4de59a0c549f28cc1c463`，Standards 0 findings、Spec 0 findings；旧 head 的 2 个 P2 documentation findings 均已修复；product code/tests unchanged。
- C14-F03 Supervisor-gate compatibility snapshot：fresh fetch 已验证 `origin/main@02890a4d08721ce7aa4ccb42d940522c26b31ac2` 与 reviewed head `8dc8b40515414cf511d4de59a0c549f28cc1c463` 兼容，PR 当时为 `CLEAN / MERGEABLE`。
- C14-F03 PM compatibility snapshot（`2026-08-13T23:04:09+08:00`）：该时点观察到 live `origin/main@90c87b67f244011f2f536a8679ee86deaa0cf014`、branch/PR tip `eb499d4ba3badc787562486634de811b6a67a99b`，PR #338 为 `CLEAN / MERGEABLE`；这是交接时点快照，不是 enduring current/new-main claim。
- C14-F03 证明：`go test -count=1 ./internal/xraymodel/transport` PASS；touched Go `gofmt -l` 与 `git diff --check` 无输出。
- C14-F03 路径/变更边界：四个 allowed paths 为 `internal/xraymodel/transport/validation.go`、`internal/xraymodel/transport/validation_test.go`、`docs/pm/PM06/README.md`、`docs/pm/PM06/workers/c14-f03-validate-transport-337.md`；本轮仅同步文档，产品代码/tests unchanged。
- C14-F03 Supervisor acceptance：accepted product head `3282bb765bee82a15713bfdee73cafa72257271c` 已通过独立 Standards 0 / Spec 0；PR [#338](https://github.com/wcyws/xui/pull/338) 已以 merge commit `f9a5faadc7c6e7af7a82b81236831d7405444a7c` 合入 `main`，Issue #337 已关闭/completed；Supervisor post-merge `go test -count=1 ./internal/xraymodel/transport` PASS，`main == origin/main` clean。
- C14-F03 closeout：唯一 Ready docs-only PR [#378](https://github.com/wcyws/xui/pull/378) 仅更新本 README 与既有 Worker note并保持未合并；未运行产品测试、未修改产品代码或 `docs/core/STATUS.md`，未启动下一 Function。
- C14-F03 限制：XMUX 留给 C16；不扩 C14-F01 types，不做 aliases/额外字段/full/final compatibility、full suite、coverage 或 exact-Xray config tests；无产品代码 blocker/debt。
- 已完成能力：C14-F01 package-owned transport constructor；C15-F06 无状态 `GenerateRealityShortID()` 使用 `crypto/rand.Reader` exact read 8 bytes 并返回 16-char lowercase hex，随机源失败返回空串与原 error
- 阻塞/待协作：无
- C15-F06 冻结边界：8 个 `crypto/rand` 字节编码为 16 个 lowercase hex 字符；成功非空，随机源失败返回空串与 error；public API 无输入，只允许 package-private reader test seam
- Reference：Xray-core `v26.7.28` / `5ca6f4b7d4dc20a881d4330e498892697627ec0c`；本任务只查看 `infra/conf/transport_security.go`，采用 8-byte 槽位、hex 与 16-char 上限，拒绝复制完整 REALITY config/build
- 调用与依赖：active catalog owner 为 PM06、active call graph 无 C15-F06 边；无需 side、shared IR/schema、keypair/certificate provider 或产品裁决
- 合并与证明：PR [#306](https://github.com/wcyws/xui/pull/306) product head `8e17f8622a4f186aaaec47bde59b66e5b832ff91` 已以 merge commit `cd4c3b4fa1cb30adb719c31890c5d3f0f897d88d` 合入；Supervisor merged-main fresh `go test -count=1 ./internal/xraymodel/security` PASS；Issue #305 已关闭
- 相邻 C15 未开始：C15-F01..F05/F07/F08、security config、keypair、certificate、UI/API/cache 与 IR/compiler 均未启动；本 closeout 不启动下一 Function/Worker，不修改产品代码或 `docs/core/STATUS.md`
