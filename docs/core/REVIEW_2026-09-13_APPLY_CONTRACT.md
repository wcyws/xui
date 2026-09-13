# 单配置 Apply 共享合同：阶段 Review

范围为已合并产品合同与现存 Bundle/Node Apply 的跨 PM 差异，不是全仓审查或完整 Apply 验收。协调：[Issue #1169](https://github.com/wcyws/xui/issues/1169)；[任务范围](REVIEW_REQUEST_2026-09-13_APPLY_CONTRACT.md)。

## 证据与角色

Reviewer `01a0982d-2294-7a02-afd0-3d90b3d9aff0` 已于 2026-09-13 返回短证据包并完成。Supervisor 核对其正式任务 completed/idle、assigned `/home/capi/.codex/worktrees/f298/xui` 干净、HEAD `0921f53a807c068008bfa3261e158037831b13b5`。实际 capi 自身环境、`gpt-6-astra / medium`、完全访问、approval never 已核实。Review 未写文件、创建分支/PR或下级 Role。

以下实现事实为 Reviewer 对该固定主线的定向结论，不把共享 `/work/xui` 的旧代码基线当作当前实现。

## 现有能力与缺口

- `internal/contracts/bundle/bundle.go:23,81,84,275,277,317` 仍有 Slot、切槽 wire；Manifest 缺本次配置标识，ApplyResult 缺实际运行标识、Core 类型和恢复状态。`doc.go:37-40` 仍承诺旧 v1 字段稳定。
- PM08 N08-F01/F02/F03/F04 的 inspect/target/extract/policy 已实现。`internal/node/deploy/bundle_target.go:128` 强制 A/B，合法无 Slot 新 manifest 会被拒绝。ExtractBundle 只物化 `core/config.json` 与 `policy/traffic-policy.json`。
- `apply_policy.go:24` 严格解码后调用 PM10 ReplaceCurrentTrafficPolicy 原子落库，Applied=true 仅代表存储成功。现有 TrafficPolicyDocument 只含 node_usage_mode 与三类统计身份映射，不能声称用户资格或限制已经执行。
- 未找到 N08-F05/F06、N07-F03/F04、N04-F02、C19-F03、C17-F09 的实现。旧读取链仍为 SlotRepo.GetPair → SlotService.GetSlots → slot.list；PM09 `metrics/slot_snapshot.go:25` 返回 SlotPair，不能证明新 Apply 实际配置标识。
- 已合并证据：#690 core-neutral Bundle、#787 N08-F03、#824 N08-F04 完整 policy、#803 slot.list。Reviewer 已核对前三项 merge 是本基线祖先。#7/#41 仍 OPEN，其旧模型、Slot 和旧 Role 描述不得照旧派遣。

## 最小首片与 owner

`BUNDLE-CONTRACT + N08-F02` 直接适配，附 N08-F01/F03/F04 的必要消费者 fixture 更新；共享合同不新增 Function ID。PM07 为唯一 integrating owner 和共享 Bundle 永久 owner；PM08 保持 Node 校验 ownership，其他消费者例外必须在派遣里冻结，不永久改 ownership。

允许路径候选：

- PM07：`internal/contracts/bundle/bundle.go`、`bundle_test.go`、`doc.go`。
- PM08：`internal/node/deploy/bundle_target.go`、`bundle_target_test.go`、`inspect_bundle_test.go`；`inspect_bundle.go` 只修陈旧注释，extract/apply_policy 测试仅在新 fixture 实际需要时修改。
- PM01：`internal/node/install/bootstrap_test.go`、`cmd/xnode/cli_test.go` 的 Bundle fixture；不修改 bootstrap/CLI 业务。

输入保留现有容器与组件访问方式，表达 schema、目标 Node、本次 revision/config 标识、core_type/core_version、opaque Core JSON 和 PM10 独立策略。输出表达目标 Node、本次及实际运行标识、Core 类型、阶段和真实运行/恢复结果。PM07 冻结具体 wire 键与 schema 版本，不添加无需求兼容层；不将旧 stage-only 请求静默解释为立即生效。

本片只迁移合同和现有直接消费者，不能宣称新 Apply 主链已实现。

## 首片删除策略（已获用户确认）

Review 返回时尚未执行以下删除；用户随后明确回复“同意”，以下首片删除及无旧 Bundle 协议兼容策略已批准。实现由 PM07 按 [Issue #1171](https://github.com/wcyws/xui/issues/1171) 执行。

| 删除对象 | 当前作用 | 理由与影响 |
|---|---|---|
| 共享 Slot 类型、目标字段与 SwitchAfterApply | 表达 A/B 目标及可选暂存/切换 | 与已决单运行配置目标冲突；旧 Go 调用和旧 Bundle wire 不再兼容，须同步上述直接消费者 |
| stage-slot/switch 阶段 | 表达旧槽位阶段 | 替换为真实单配置阶段结果；不能默默改变旧 stage-only 请求含义 |
| N08-F02 A/B 校验、专属错误及对应 fixture | 拒绝非 A/B manifest | 新无 Slot manifest 应按新 schema 和目标校验；仍须拒绝错误 schema/Node |

建议删除并同步首片消费者，不为旧 Bundle 协议新增兼容层；该具体方案已经用户确认；范围外业务删除仍需按用户规则单独处理。

SlotRepo/GetSlots/slot.list、slots migration 和 PM09 SlotPair collector 属于后续运行状态迁移，不在首片删除范围。PM10 NodeUsageModeProvider 兼容 seam 保留。临时接收清理、失败恢复能力及产品允许的恢复副本不删除。

## 后继依赖与最小验证

共享合同先行，其后为 PM08 候选检查 N07-F03/N08-F05。完整 N07-F04/N08-F06 依赖真实 Core 启动、运行状态存取及 PM10 资格评估/限制执行；N02-F09 → C19-F03 与 PM09 实际运行标识读取是后续闭环。PM07 中心编排仍属 Wave 3，不用 no-op 绕过依赖。

首片最小验证候选：新无 Slot manifest round-trip → Inspect → 真实 MetaReader target 校验 → Extract 固定路径；错误 schema/目标拒绝；结果 round-trip 覆盖成功、旧配置仍运行、已恢复与服务不可用；opaque Core/policy 保真；现有 policy 落库不改 counter 的验证保留。

建议命令为 `go test ./internal/contracts/bundle ./internal/node/deploy` 和 `go test -run '^$' ./internal/node/install ./cmd/xnode`。Reviewer 环境未找到 Go，未运行这些测试；工具链由后续 owning PM 在自身环境解决，不是产品方向 blocker。本次只读分析不能作为测试通过证据。

已定向参考登记的 1Panel/Xboard 报告，仅采用预检/应用/恢复及中心资格职责；不据其推断 XUI 的真实回执/事务恢复，无需新增 Reference 专项。

## 下级文档责任

- PM07：README 当前状态/起步/接口、`workers/bundle-core-neutral-correction.md` 和 #7，记录首片、消费者例外、已批准删除策略与新 wire。
- PM08：README 当前状态/接口和 #41，补 F03/F04 交付证据，区分 F05/F06/N07-F04 与单配置 state 缺口。
- PM10/PM09：分别记录 collection-policy 存储与资格/限制执行缺口、SlotPair 到实际运行标识的消费迁移。PM17 当前边界保持。
- 精确 wire 冻结后同步 FUNCTION_CONTRACTS 与 active_function_ownership 的 N08-F02 合同；类型迁移不虚增调用边。PM_INDEX/REVIEWER 路由已经一致，无需改启动链。

Supervisor 负责保存本报告、用户裁决和高层生命周期，不接管 PM 的领域实现或终验。
