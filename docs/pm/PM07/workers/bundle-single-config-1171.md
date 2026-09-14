# BUNDLE-CONTRACT + N08-F02：接口与交付证据

[Issue #1171](https://github.com/wcyws/xui/issues/1171) 已关闭；[PR #1172](https://github.com/wcyws/xui/pull/1172) 合并于 `949124c7016fdb3bf3b236a801ffdf133675a53d`，产品提交 `9742ddefbc88318aba72bc16e87170274b0c9e3b`。共享 Bundle 由 PM07 唯一维护，Node target 仍归 PM08；本次跨 PM 文件例外未改变永久 ownership，也未增加 Function/调用边。当前能力与后续依赖见 [PM README](../README.md)。

## 输入与容器

`internal/contracts/bundle` 只依赖 stdlib，容器 wire 为 `{"manifest":...,"components":[...]}`。`NewBundle`、`AddComponent`、`Manifest`、`Components`、`CoreConfig`、`TrafficPolicy` 继续提供访问；同 kind 组件替换，Core/policy 保持 opaque `json.RawMessage`，不解析其业务语义或重写 Draft。组件媒体类型保留 v1，不与 Bundle schema v2 混淆。

Manifest 使用 `SchemaVersionV2 = "bundle.xui/v2"`，字段为 `schemaVersion`、`nodeId`、`revisionId`（中心本次配置身份）、`core_type`、`core_version`、`components`。不含 Slot 或 SwitchAfterApply，无旧 Bundle 协议兼容层。

## Node 直接消费

- `BundleTargetValidator.ValidateBundleTarget` 仅接受 v2，拒绝空/错误 schema、空 Node 与非 exact 本地 Node；只读 `MetaReader.GetMeta("node.id")`，保留 metadata cause、非 Slot 错误分类和 `NODE_BUNDLE_TARGET_VALIDATE`。诊断包含 schema/node_id/revision_id/phase，不含 Slot 或 payload。本函数不校验 revision 内容、Core 配置或 policy 业务。
- v1（含旧 stage-only）按 schema unsupported 拒绝，不解释为立即生效。Inspect/Unmarshal/Extract 是容器/文件叶子能力，schema 拒绝属于 target，独立 Extract 不等于 Apply。
- Extract 固定物化 `core/config.json` 与 `policy/traffic-policy.json`；policy 交 PM10 独立类型与存储。PM08 后续已有 `CheckBundleConfig` → `CheckCandidateConfig` → Xray `TestConfig`，配置检查结果仍不等于运行成功。

## ApplyResult 与阶段

ApplyResult wire 为 `nodeId`、`revisionId`、`runningRevisionId`、`core_type`、`runtimeState`、`status`、`stages`。未知或不可用时运行标识为空；它与运行状态仓库的 `sourceRevisionId`/`requestedRevisionId`/`runningRevisionId` 不是同一 DTO，迁移来源不得当作本次请求或已确认运行标识。

| runtimeState | 含义 |
|---|---|
| applied | 请求配置确实运行 |
| unchanged | 应用失败后旧配置始终运行 |
| restored | 应用失败后已恢复旧配置 |
| unavailable | 无运行服务 |
| unknown | 回执或运行事实未知；不证明节点成功、失败或恢复 |

阶段词汇为 validate、extract、check-config、apply-config、apply-policy、reconcile-limits、restore、record；不含 stage-slot/switch。Status 保留 pending/running/succeeded/failed/skipped，StageResult 保留 name/status/error/detail；unknown 示例为待确认状态与空阶段，不制造节点回执。

整体 succeeded 必须以实际运行、匹配策略及已知限制确认作为依据，policy 存储成功不足以成立。类型定义与序列化本身不执行这些判定，也不实现 Apply、限制执行或失败恢复。

## 后续迁移与保留边界

[PR #1184](https://github.com/wcyws/xui/pull/1184) 已完成单运行状态存取、服务、IPC 和 PM09 读取基础。v6 将唯一旧 active 元数据存为未核实 source 后删除旧槽表，不保留 slot.list 或旧 Go API；历史 migration、其他 state/计数/raw baseline、物理配置/二进制与失败恢复能力仍保留。精确迁移合同见 [PM08 运行状态证据](../../PM08/workers/running-state-1182.md)。

完整 Apply writer、PM10 资格/限制重施加及失败恢复编排、中心固定部署 revision 与已应用确认仍未闭合。已存在的持久化/IPC 不应重做，尚缺的运行和恢复链也不能因删除 A/B 文档而抹掉。

## 独有交付验证

#1172 在产品提交 `9742ddef` 以 Go 1.27.1 通过 Bundle/deploy 测试、install/CLI compile-only、gofmt 与 diff check；PM 独立复核通过。命令为 `go test ./internal/contracts/bundle ./internal/node/deploy` 和 `go test -run '^$' ./internal/node/install ./cmd/xnode`。这些是当时交付证据，本轮文档修订未重跑产品测试。

证明包括新 manifest round-trip → 真实 Init/Reopen → Inspect → MetaRepository target → Extract 两个固定文件及 opaque 内容、错误 schema/Node、cause/只读不变、五种结果 round-trip、Error/Detail 保留和现有 policy/counter 不变。结果样例经修正，unknown 不附伪造的失败或成功阶段。

当时实际代码/测试范围为 bundle 的 bundle.go/bundle_test.go/doc.go，deploy 的 bundle_target.go/bundle_target_test.go/inspect_bundle_test.go 与 inspect_bundle.go 注释，以及 install/bootstrap_test.go、cmd/xnode/cli_test.go 的 Bundle fixture。Extract/policy 业务未改；这些历史差异不构成今后的编辑授权。
