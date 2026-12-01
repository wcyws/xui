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

## PM 独立验收

原 Worker 补正后的固定源码为 `17d6117c99b7564f6a1da4f68118cf3e64fbc634`。PM 独立验证生产 SPA 和 Go 构建、定向组件测试，复用现有 Docker 运行层及打包脚本。Debian 12.15 amd64 来宾安装前 Docker 20.10.24（overlay2）无镜像、容器和卷，安装目录尚不存在。执行正式 [固定下载命令](../../PM00/CONTROLLER_DEPLOYMENT.md#一键部署简体中文管理中心-2260)，GitHub 下载资产 SHA256 为 `563f4ca31fcc8023a88b76e6285590a997ded950da23c00ebe7b1e74e15afbcf`。实测运行镜像 ID 为 `sha256:ddd526b579392d63d3c9d0a3e9facb86f9c89a26e6a8345870ac8651d94d6195`，经 HTTP 取到的嵌入 SPA 资源与固定构建字节一致。

| 新包正常入口及实际操作 | 独立结果 |
| --- | --- |
| 建立凭据、独立节点并测试 SSH，按需初始化 | SSH 的 DNS、连接、认证、命令四项均为 true。初始化任务 `8d2152b7700d2f2a55026ac694f28c6c` 为 `succeeded/completed`，结果 `managed`，组件 v0.1.6。 |
| 首次保存 A 和 B | A 为 7 GiB、收发之和。保存业务草稿和已启用绑定后，B 为 3 GiB、启用。两次均 HTTP 200 并持久保存。节点回执均 `saved=true`、`unknown/unavailable`、阶段 `source`。浏览器显示中文来源失败、从未成功下发时的操作和已下发时的检查动作。 |
| 从两张表单进入部署并手动下发一次 | 两次导航初始未选节点，观察到导航只读。手动选同一节点、点击下发后 HTTP 202 返回任务 `119be4d01699c447d2c6fb4cb82475c3`。刷新和另开任务记录读到同号 `succeeded/applied`，SSH exit 0，六阶段成功。Xray 26.7.28 的已加载配置与监听均包含新建的 VLESS 入站，独立节点确认修订 `6c32287f556ff7ed15f3cbc1acddc107`。 |
| 实际无回执 | 新建一条指向未监听 SSH 端口的测试节点。在正常 A 表单提交后 HTTP 200、`saved=true`、`received=null`，保留两个原错误码。页面显示节点保存和执行未知及 SSH 检查，中心手动重读保留提交值。 |
| 已应用后实际来源读取失败 | 在独立 Node 暂移该次已应用修订的保留来源文件，正常 B 表单返回 HTTP 200、节点已保存资格、`source/unavailable`。页面给出已下发节点的任务和版本检查。来源文件以原摘要复位。节点随后重建 Core，独立读回看到业务入站仍监听，Agent 周期记录同一修订，但运行快照报告 `confirmed=false/window_invalid`。以上正常应用的正向快照取故障前。 |

原 [#2256 的首次成功下发](../../PM00/CONTROLLER_DEPLOYMENT.md#从发布包独立验收)及[主管在原包上的无回执实测](https://github.com/wcyws/xui/issues/2260#issuecomment-7079217096)作为旧版对照。组件测试经正常页面和 REST 客户端使用构造回执覆盖读取绑定、恢复运行配置的中文，以及不同节点的部分完成、未适用、无绑定和历史呈现。新包实测范围为上表，业务入站限回环，本次没有用外部客户端流量作证明。初次打包的基础层文件校验错误及一次 SSH 界面探针误等信任对话均留存。在独立构建来宾重取固定基础层得到正式包，原创建的节点在随后显式 SSH 测试后用于初始化和验收。
