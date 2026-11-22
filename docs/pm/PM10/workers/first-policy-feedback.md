# 首次保存节点和客户端额度后的反馈 #2260

[任务 #2260](https://github.com/wcyws/xui/issues/2260) · [主管 tracking #1403](https://github.com/wcyws/xui/issues/1403) · [A/B 保存合同 #1811](explicit-policy-entry.md) · [首次正式发行](../../PM00/CONTROLLER_DEPLOYMENT.md#一键部署简体中文管理中心-2256)

## 唯一结果

空库用户在“节点工作区”和“客户端”通过原表单保存 A 或 B 后，能从当前结果看懂中心保存、逐节点保存与本次执行，在符合首次下发条件时找到已有“部署应用”，选择回执中的同一节点，点击“下发已保存配置”，核对本次受理的任务及应用终态。出现真实同步错误，用户能按节点检查。涉及 C29-F02/F08，消费原 C23-F01/F03/F12 的响应。

1. 仅在原保存成功结果显示中心已保存。“中心自动周期”继续读取中心 A 的原返回。节点保存、适用、执行及恢复取该节点的有效回执；缺回执显示节点保存与执行均未知，不能用中心值、总错误码或非零命令退出代替节点事实。B 的节点保存是收到资格，额度仍在中心；无绑定、未找到目标、无回执、不适用、部分执行、明确成功继续区分。
2. 若有效回执报告来源阶段失败且保存成功、执行不可用，显示来源核对失败和原错误。用条件句说明：如果这个节点从未成功下发过业务配置，去“部署应用”选择同一节点，点击“下发已保存配置”，刷新查看本次任务，或在“任务记录”核对同一次任务。若此前已成功下发，先在任务记录核对该节点最近的部署结果和运行版本，并查看本次执行报告。来源阶段和 `traffic.policy_sync_failed` 不能判定是否首次。B 按每个实际目标分别解释，不能把其他节点的成功或失败并入同一结论。
3. 缺回执并有运输或协议错误，保留原码，提示去“节点工作区”选择该节点并“测试 SSH 连接”；若 SSH 正常，检查节点管理组件。有效失败回执与 `*.transport_failed` 可并存，非零命令退出也会产生该码，保留有效事实和原码，不把两者直接诊断成 SSH 断开。其他失败仍可查失败阶段及原执行/恢复详情。保留部分成功、未适用和无绑定的原提示，已有明确完成的节点不显示首次指引。
4. 链接只导航到现有入口，仍由用户选节点、显式下发并按原 Task ID 读回。沿用原 PATCH、GET、适用判断、执行完成条件与失败码；仍由既有业务链保存和同步。历史同步面板对同一 `NodeResult` 的调用维持既有历史呈现。

## 直接链路与复用

- 产品权威为 [中心保存与节点应用](../../../core/PRODUCT.md#中心保存与节点应用)、[两层流量与限制](../../../core/PRODUCT.md#两层流量与限制) 和 [架构显式 A/B](../../../core/ARCHITECTURE.md#4-xray-配置有单一生成路径)。现行 `receiveNodeQuota` / `receiveEligibility` 先持久保存各自节点值，再由 `pairedSource` 读取当前策略和保留来源。没有已应用业务版本、运行记录不符或已应用来源读失败，都可落在 `source`。中心的 A/B SSH sender 在非零退出时保留可校验回执，同时可返回 transport 码。
- 直接复用基线 `c93b1d6c` 的 `NodeQuotaEditor`、`ClientPolicyEditor`、`PolicyResults`、`stateLabel`、现有 Xray 配置页的 React Router 部署链接及 `DeploymentsPage` 的明确选节点、Push 与 Task 刷新。实际路由为 `/deployments` 与 `/tasks`。3x-ui 固定 `2730e4d0` 的 `frontend/src/pages/index/{IndexPage,OverviewActionBar}.tsx` 用显式按钮重启后重读状态，最新 `5297fd3c` 的同一入口仍如此。该入口直接重启单机 Xray，不能代替本产品的保存结果、跨端下发和原任务回读。
- 旧版实测按版本复用。#2256 的 A/B 首次保存、原手动下发和同号任务成功见发行说明。主管在同一原包的独立临时库用未监听的 Node SSH 端口亲验 A 保存返回 HTTP 200、`saved=true`、`received=null`、`policy.transport_failed` 与同一总错误码，手动重读中心值仍在。两者均为旧版观察。

## 权限、工作区间与交付材料

唯一 integrating PM 为 `PM10-2260`，直属 `SUPERVISOR`，唯一产品分支 `codex/pm10-first-policy-feedback-2260`，产品基线 `c93b1d6c3ef8cc7c724b421bcd0487f09877bb8f`。PM 维护本文、PM10 README 及获准的 PM00 发行新增说明，负责只读核原件、独立发布包终验、唯一 PR、合并、发行和主管交回。PM 本任到页面独验、同一 PR、可执行固定安装命令及脱敏交付。同步含义或诊断协议变化、并发写、#2250 保管、范围明显增长或上下文压力沿直属链复核。原发行、#2250 和两试用由原链保管，独验用 PM 自建来宾。

唯一 Worker `W10-2260` 负责两个正常表单的一份共享结果和可运行证明。Worker 单写 `web/src/features/traffic/PolicyResults.tsx`、确需时其两个直接表单 `NodeQuotaEditor.tsx`、`ClientPolicyEditor.tsx` 及 `web/tests/PolicyEntryPage.component.test.mjs`，个人验证置于其 assigned 的 `.local`。复用该 component test 正常页面和 REST 形状，标明构造回执，覆盖 A/B 来源条件、实际不可判断首次的错误/缺回执、原无绑定及阻止导航自动下发。最小命令为 `cd web && npm ci && node tests/PolicyEntryPage.component.test.mjs`，并定向核类型或构建。Worker 交 detached commit、命令、实测范围及缺口，由 PM 亲自核生产链，继续实质问题走同一结果。

Worker 本任到一个可验收的页面修正和可运行证明实际交付 PM；需要超出上列文件、改变回执或同步含义、发现单写/资源冲突、证明显著增长或上下文承压时沿 PM 复核范围与接续。模型 Sol/max 适合一个现有共享组件和确定回执。唯一启动链见 [docs 入口](../../../README.md)，直接读本任务、上列产品章节、[原网页合同](explicit-policy-entry.md#5-最小-http三态与网页合同) 和 [通信](../../../core/CODEX_ROLE_WORKFLOW.md#回执与报告)。主管只接收 PM 脱敏正式材料。

PM 按构建源和包摘要独立安装新版本，用正常页面配置 A、业务草稿、客户端与绑定、B；真实保存得到首次前回执，经已有部署入口发一次下发并按同一 Task ID 核应用。另用新包的自有测试环境制造真实失败并检查相应反馈，优先核无回执与已应用后的来源故障。固定安装命令与实测范围随同一个产品结果发布。现行实测、按版本复用的原件、构造回执各据实际记录。无已批准的新增未完成债。
