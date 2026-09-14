# 单配置 Apply 共享合同：删除批准与技术依据

范围是 Bundle/Node Apply 的跨 PM 合同差异，非全仓或完整 Apply 验收。原协调：[Issue #1169](https://github.com/wcyws/xui/issues/1169)。

## 技术依据

原只读检查基线 `0921f53a807c068008bfa3261e158037831b13b5`：Bundle 的 Slot、SwitchAfterApply、stage-slot 与 target 的 A/B 校验无法表达已决单运行配置；ApplyResult 不能证明实际运行标识。该检查未运行产品测试。

共享 Bundle 由 PM07 唯一拥有，Node 校验/执行归 PM08，独立策略归 PM10。`ApplyPolicy` 的存储成功只证明策略落库，不证明资格或限制已执行；运行成功必须依据真实节点结果。用户目标及架构分别见 [PRODUCT](PRODUCT.md)、[ARCHITECTURE](ARCHITECTURE.md)。

## 已批准的首片删除范围

用户已明确同意以下删除及不兼容旧 Bundle 协议的策略；批准原文见 [capi 接替与首片批准](../archive/2026-09-13_USER_SUPERVISOR_CAPI_TAKEOVER.md)。

| 删除对象 | 原作用 | 原因与影响 |
|---|---|---|
| 共享 Slot 类型、目标字段与 SwitchAfterApply | A/B 目标及可选暂存/切换 | 与单运行配置目标冲突；旧 Go 调用和 Bundle wire 不再兼容，直接消费者同步 |
| stage-slot/switch 阶段 | 旧槽位阶段 | 替换为单配置阶段结果，不将旧 stage-only 请求静默解释为立即生效 |
| N08-F02 A/B 校验、专属错误及 fixture | 拒绝非 A/B manifest | 按新 schema 和目标校验，错误 schema/Node 仍须拒绝 |

本片仅迁移共享合同和直接消费者，不包含完整 Apply。原首片未授权删除 SlotRepo/GetSlots/slot.list、slots migration 或 PM09 SlotPair collector；后续单运行状态迁移的独立批准见 [运行状态报告](REVIEW_2026-09-13_RUNNING_STATE.md)。PM10 NodeUsageModeProvider 兼容 seam、临时接收清理、物理配置/二进制和必要失败恢复能力不在本片删除范围。

## 交付与有效合同

- [PM07 单配置 Bundle 任务](../pm/PM07/workers/bundle-single-config-1171.md)及 [PR #1172](https://github.com/wcyws/xui/pull/1172)承载具体 v2 wire、直接消费者与验证证据。
- [PM08 候选配置检查](../pm/PM08/workers/n07-f03-check-candidate-config-1173.md)与 [Bundle 配置检查](../pm/PM08/workers/n08-f05-check-bundle-config-1175.md)承载后续检查合同。

Bundle 保留 schema、目标 Node、本次 revision/config 标识、Core 类型/版本、opaque Core JSON 和 PM10 独立策略；结果区分本次与实际运行标识、阶段和真实运行/恢复结果。不能以 policy 落库、上传、语法检查或 unknown 回执替代 Apply 成功。具体字段和实现以对应 PM 任务及 current catalog 为准。

原分析定向参考登记的 1Panel/Xboard 报告，仅采用预检/应用/恢复及中心资格职责，不据其推断 XUI 的真实回执或事务恢复。
