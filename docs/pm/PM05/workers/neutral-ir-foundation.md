# Worker — NEUTRAL-IR-FOUNDATION

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM：PM05
- 任务名：`NEUTRAL-IR-FOUNDATION`
- GitHub Worker issue：#25 — `[PM05][C11-F01/F02/F03/F05] Neutral IR foundation`
- PM tracking issue：#22
- Branch：`pm05/neutral-ir-foundation`（从 `main` @ `c914ec8` 新建）

## Function ID 声明

本任务实现以下四个 Function ID，作为 PM05 的 Neutral IR 机械基础层：

- C11-F01 `NormalizeDraft(draft)` — `pure_or_adapter`，输出 warnings。
- C11-F02 `ResolveReferences(draft, clients, profiles)` — `service`，缺失引用返回 `VALIDATION_REF_MISSING`。
- C11-F03 `ValidateGraph(ir)` — `pure_or_adapter`，错误带 object ID/path，返回 `ValidationReport`。
- C11-F05 `ComputeIRFingerprint(ir)` — `pure_or_adapter`，相同语义应稳定。

**不实现（明确排除）**：

- C11-F04 `BuildNodeIR(input)` — orchestrator，依赖 Inbound/Outbound builder，本轮不实现；本任务的 example 只展示 Normalize → Resolve → Validate → Fingerprint，不伪装成 BuildNodeIR。
- C11-F06 `UpgradeIRSchema(old)`、C11-F07 `MergeRawPatch(rendered, patch)` — 留给后续 Worker。
- C12 Inbound builder（`BuildVLESSInboundIR` / `BuildHysteria2InboundIR`）、C13 Outbound builder、PM06 Compiler（C17）、最终 Xray JSON。

## 数据边界

Neutral IR 是 UI 与最终 Xray JSON 之间的中间层。本任务定义**最小**自有类型，**不复制** PM17 Draft repository/state、PM04 GlobalClient repository、PM10 Traffic Policy state，也不嵌入 UI DTO：

- `NodeDraft`：PM05 自有的中性 Draft 视图（`NodeID`、`Inbounds`、`Outbounds`、`SchemaVersion`），只承载 Normalize/Resolve/Validate/Fingerprint 需要的字段。它是 `NormalizeDraft` 的输入，不是 PM17 持久化实体。
- `GlobalClient` / `Profile`：中性引用目标（`ID`、标识字段如 UUID/auth、`Name`），供 Resolve 展开 ClientRef / ProfileRef；不带额度、不带 binding 状态。
- `NormalizedDraft` / `ResolvedIR`：规范化与解析后的稳定中间结果。
- `ValidationReport`：结构化校验结果，不直接生成 Xray JSON。
- `NodeIR`：最小节点 IR 视图，作为 `ComputeIRFingerprint` 的输入。本任务只定义足够计算 fingerprint 的字段；完整 `NodeIR` 由 C11-F04 `BuildNodeIR` 组装，不在本任务范围内。

### Traffic Policy 红线

Traffic Policy 在本任务中**只能**作为独立引用 ID/metadata 出现（如 `InboundConfig.TrafficPolicyRef`，仅字符串 ID）。不保存额度、不修改 Draft、不嵌入策略生命周期，也不依赖 PM10。这与产品红线“Traffic 模块修改 Draft / 中心 Push 以中心 Draft 为准”一致。

### P0 协议范围

P0 入站协议仅 VLESS 与 Hysteria2。Neutral IR 类型为二者预留中性扩展点（`Protocol` 字段、`ProtocolConfig json.RawMessage`），不实现其他 Inbound，也不实现 C12/C13 builder。

## 允许与修改路径

- `internal/xraymodel/ir/**`（`doc.go`、`types.go`、`errors.go`、`normalize.go`、`resolve.go`、`validate.go`、`fingerprint.go`、各 `*_test.go`、`example_*_test.go`、`testdata/*`）
- `docs/pm/PM05/README.md`（状态区）
- `docs/pm/PM05/workers/neutral-ir-foundation.md`（本文件）

## 不在本任务处理

- `go.mod` 不改动。
- 不修改 `internal/contracts/**`（消费 PM00，不修改）。
- 不修改 `internal/xraymodel/inbound/**`、`outbound/**`（未实现，留空）。
- 不修改 PM17 Draft repository/state、PM10 Traffic Policy、PM06 Compiler、Web、SSH、Deployment、Node Runtime。
- 不修改全局 core/catalog/route 文档。
- 不引入反射驱动框架、通用 schema engine、插件系统或复杂安全验证。

## 主要代码路径

- `internal/xraymodel/ir/types.go` — Neutral IR 输入/输出类型（`NodeDraft`、`GlobalClient`、`Profile`、`NormalizedDraft`、`ResolvedIR`、`NodeIR`、`ValidationReport`、`Validation` 等）。
- `internal/xraymodel/ir/errors.go` — PM05 自有稳定 error code（`validation_ref_missing`、`validation_graph`、`validation_normalize` 等），基于 PM00 `errors.Code`。
- `internal/xraymodel/ir/normalize.go` — C11-F01 `NormalizeDraft`。
- `internal/xraymodel/ir/resolve.go` — C11-F02 `ResolveReferences`。
- `internal/xraymodel/ir/validate.go` — C11-F03 `ValidateGraph`。
- `internal/xraymodel/ir/fingerprint.go` — C11-F05 `ComputeIRFingerprint`。
- `internal/xraymodel/ir/doc.go` — ownership、依赖方向、稳定性承诺。
- `internal/xraymodel/ir/testdata/*` — golden/round-trip fixture。

## 契约要点

- C11-F01 `NormalizeDraft`：
  - 稳定处理顺序（inbound → outbound，按稳定 key 排序）、空集合返回空切片而非 nil、补默认值（端口、tag 去重建议）、清理 UI-only 字段、输出 warnings。
  - **不修改调用方输入**（deep-copy 后返回新结构）。
- C11-F02 `ResolveReferences`：
  - 解析 client / profile / tag 等中性引用，缺失引用返回 `Result[ResolvedIR]`，其 error code 为 `validation_ref_missing`，`Context` 含 `object_id`/`object_type`/`ref`/`path`。
- C11-F03 `ValidateGraph`：
  - 检查重复 ID、重复 tag、悬空引用、端口冲突、入站→出站依赖循环/不可达（Neutral IR 层面可判定的部分）；返回结构化 `ValidationReport`，每条 `Validation` 带 severity、code、object ID、path、message；**不生成 Xray JSON**。
- C11-F05 `ComputeIRFingerprint`：
  - 对语义相同但 map 顺序、输入顺序、无意义格式不同的 IR 生成相同 SHA-256；真实语义变化必须改变 fingerprint。用确定性规范序列化（排序键 + 排序切片）实现。

## 验证计划

- 表驱动测试：正常、空值、重复 ID/tag、缺失引用、端口冲突、循环/悬空、输入不被修改。
- golden/round-trip fixture：覆盖 NormalizeDraft 结果与 ValidationReport。
- fingerprint 测试：map 顺序、集合顺序、格式差异（同一 IR 不同构造路径）→ 相同 hash；真实语义变化 → 不同 hash。
- 错误测试：`errors.Is(err, ErrValidationRefMissing)` 成立；`errors.As` 取出 `*DomainError`，`Context` 含 object ID/path。
- example test：展示 Normalize → Resolve → Validate → Fingerprint，**不**伪装为 C11-F04 BuildNodeIR。
- 命令：`gofmt -l internal/xraymodel/ir`、`go vet ./internal/xraymodel/ir`、package tests、`go test ./...`。
- 检查 imports：ir 包不导入 Compiler/Draft persistence/Traffic/业务包；只依赖标准库 + `internal/contracts/errors` + `internal/contracts/result`。

## 完成证据（验证命令与真实结果）

- `gofmt -l internal/xraymodel/ir/` → 空（干净）。
- `go vet ./internal/xraymodel/ir/` → 无输出（通过）。
- `go test ./internal/xraymodel/ir/` → `ok ir`（含表驱动、golden、fingerprint 稳定性、example）。
- `go test ./...` → 当前 tree 的全部 4 个包均通过：`internal/contracts/bundle`、`internal/contracts/errors`、`internal/contracts/result`、`internal/xraymodel/ir`。
- 依赖证据（`go list`）：
  - 非测试导入：`bytes`、`crypto/sha256`、`encoding/hex`、`encoding/json`、`errors`、`io`、`math/big`、`sort`、`strconv`、`strings`（标准库）+ `internal/contracts/errors`、`internal/contracts/result`。
  - 测试导入（含 external tests）：`encoding/json`、`errors`、`fmt`、`os`、`path/filepath`、`reflect`、`testing` + `internal/contracts/errors`、`internal/xraymodel/ir`。
  - 禁止导入检查：无 `internal/controller/**`、`internal/node/**`、`xraymodel/inbound`、`xraymodel/outbound`、compiler、drafts、traffic 包导入（grep 命中仅为注释/字段/JSON key 文本）。
- `go.mod` 未改动（保留 `module github.com/wcyws/xui`、`go 1.25.0`）。
- golden 生成方式：`IR_UPDATE_GOLDEN=1 go test ./internal/xraymodel/ir/ -run TestGolden`；fixture 为 `testdata/normalize_input.json` → `testdata/normalize_golden.json` 与 `testdata/validate_golden.json`。
- 工具链：Go 1.25.0（`/usr/local/bin/go`）。无新增依赖。

## 临时变通与技术债

- 无功能性变通。
- 技术债（已在 PM05 README 记录）：
  1. C11-F04 `BuildNodeIR`、C11-F06/F07、C12/C13 builder、Compiler、最终 Xray JSON 未实现（按本任务范围排除）。
  2. Neutral IR 目前只承载单个 `OutboundConfig.DependencyOutboundID` 建图边；本轮已实现该边的悬空与真实环校验。更丰富的 relay/route 语义仍留给后续 builder，本任务不实现。
  3. Neutral IR 的 protocol payload 为不透明 `json.RawMessage`，本任务不解析其语义（留给 C12/C13 builder）。

## Reviewer 修复任务（2026-08-08）

- 正式 Worker Session：新建 `gpt-5.6-luna`、reasoning `max` Session；沿用本 Worker issue #25、原分支与 PR #30，不新开平行实现分支。
- Function ID 边界：仍仅为 C11-F01、C11-F02、C11-F03、C11-F05；五条 review finding 是原声明能力的缺口修复，不新增 Function ID。
- C11-F05：JSON number 必须在不经 `float64` 的前提下保留任意大整数/高精度小数，并将等值表示规范成唯一的结构化 scientific base-10 形式：系数去除前导/尾随零，指数使用任意精度十进制整数；不得按指数数值展开巨量零。至少证明 `1`/`1.0`/`1e0` 相同 fingerprint、`9007199254740992` 与 `9007199254740993` 不同；不得经 `float64` 折叠。
- C11-F02：在 PM05 Neutral IR 中增加显式、可达的 inbound profile reference 及 resolved profile 表达；缺失/空 profile ID 使用既有 `VALIDATION_REF_MISSING` 语义和 object/ref/path context。Profile payload 继续保持 opaque，不实现 C12 builder。
- C11-F03：增加 Neutral IR 可表达的最小 outbound dependency edge，并实现真实 dangling/cycle validation 与回归测试；dependency edge 也必须进入 fingerprint。只建图和校验，不实现 relay、route builder 或 C13 outbound builder。
- C11-F03：在保证执行的校验点拒绝 inbound 的 Freedom/Blackhole/WireGuard/SOCKS/HTTP/任意未知协议；P0 inbound 只允许 VLESS/Hysteria2，outbound 协议范围不因此缩窄。
- C11-F01：完整 `NormalizedDraft.Warnings` 必须独立于调用方 slice 顺序与 map iteration；增加重排等价 Draft 的完整结果比较。
- 允许路径不变：`internal/xraymodel/ir/**` 与本 Worker 文件；PM05 README 由 PM 在验收后更新。禁止修改 `go.mod`、`internal/contracts/**`、其他 PM 路径及全局 core/catalog/route 文档。
- 完成证据：逐条 reviewer regression、`gofmt -l internal/xraymodel/ir/`、`go vet ./internal/xraymodel/ir/...`、`go test ./internal/xraymodel/ir/...`、`go test ./...`；提交并推送原分支，但不得合并 PR、不得自行回复或解决 review threads（由 PM 复核后处理）。

## Reviewer 修复完成证据（2026-08-08）

- C11-F05：`canonicalizeJSON` 使用 `json.Decoder.UseNumber` 后，将合法 JSON number 规范为唯一的结构化 scientific 表示（`coefficient e exponent`）：系数去除前导/尾随零，指数以 `math/big.Int` 任意精度折算；不经过 `float64`，不按指数数值展开零。回归覆盖 `1`/`1.0`/`1e0` 等值、负零、任意大正/负指数等值、输出长度有界，以及 `9007199254740992` vs `9007199254740993`。
- C11-F05：`Profile.Name` 作为展示字段不进入 semantic fingerprint；仅重命名保持 fingerprint，相同 ID/Config 的 ID 或 Config 改变仍会改变 fingerprint。
- C11-F02：`InboundConfig.ProfileRefs` 可达，`ResolvedInbound.ResolvedProfiles` 保留解析结果；空/缺失 profile 均返回 `xray.ir.validation_ref_missing`，context 含 `object_id`/`object_type`/`ref`/`path`；`Profile.Config` 原样 opaque copy。
- C11-F03：`OutboundConfig.DependencyOutboundID` 仅作为 Neutral IR 建图字段；回归覆盖 forward-edge、dangling dependency 与真实 cycle，且 dependency edge 纳入 fingerprint。
- C11-F03：`ValidateGraph` 拒绝 inbound 的 Freedom/Blackhole/WireGuard/SOCKS/HTTP/未知协议；VLESS/Hysteria2 通过，outbound 协议范围未收窄。
- C11-F01：warnings 按完整字段稳定排序；重排等价 Draft 的完整 `NormalizedDraft`（含 warnings）相同。
- `gofmt -l $(rg --files internal/xraymodel/ir -g '*.go')`：无输出；`git diff --check`：通过。
- `go vet ./internal/xraymodel/ir/...`：通过；`go test ./internal/xraymodel/ir/...`：通过；`go test ./...`：全部通过。
- 本轮改动路径仅为 `internal/xraymodel/ir/**` 与本 Worker 文件；未改 `PM05/README.md`、`go.mod`、`internal/contracts/**` 或其他 PM/core/catalog/route 路径。

## 完成后

完成上述 Reviewer 修复、测试、提交并推送原分支后暂停，交 PM05 复核。不自行合并，不启动 PM05 下一任务。
