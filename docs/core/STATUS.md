# XUI 当前状态

更新时间：2026-09-13。以下为 Supervisor 最近核对的高层事实；Git/GitHub/Role 与代码使用前仍须 fresh 查询。

## 当前接替与收口

用户已指定 `01a09a65-32e3-7830-890c-62247d25832b` 接替故障中断的 Supervisor `01a099dd-2ed9-7d70-96f2-fb0df46a1730`。当前 assigned `/work/xui`，实际 rollout 为 Astra medium、danger-full-access/approval never；capi 自身 HOME/CODEX_HOME/config/auth ownership、sudo 与 GitHub wcyws 已核验。

前任在 C17-F07 的 PM 最终返回前中断，文档任务 [#1229](https://github.com/wcyws/xui/issues/1229) / [#1230](https://github.com/wcyws/xui/pull/1230) 仅提交冻结状态，原计划的 RAW_PATCH 交接文件尚未落盘。本次继续同一文档分支/PR，保全 c002 和共享工作区，补齐实际接管记录，不重复创建继任任务。

接管 fresh `origin/main` 为 `df35321ea8366d3cfadb8d3fbf9f9d140e552087`。#1228 MERGED、#1227 CLOSED；此前文档 #1224 MERGED、#1223 CLOSED。原 STATUS 中“C17-F07 未实现”和“#1224 OPEN”均已过期。

PM06 原任务 `01a09a0a-0245-70c1-b317-604bc26ee636` 已恢复并最终返回；native wait 确认 completed/error null，随后归档成功且归档列表确认。Worker 已由 PM 核对自然完成并仍归档，无待返回 PM/Worker。final `470888f2` 与 merge 全树相同，compiler tree `926e337bd79695c494c34d79d06b70f626e21bc3` 与独立验收一致；[最终持久证据](https://github.com/wcyws/xui/issues/298#issuecomment-5652852426)已回读。PM 0bd4 与 Worker e0fe 在 intake 已缺失，来源未核实；原本地/远端产品分支已无。前任 Supervisor 归档工具已成功，c002 保留。接管细节见[故障接管记录](SUPERVISOR_HANDOFF_2026-09-13_RAW_PATCH.md)。

## 已交付能力

- **高级配置合并与保护**：C11-F07 RFC7396 helper [#1226](https://github.com/wcyws/xui/pull/1226)，C17-F07 [#1228](https://github.com/wcyws/xui/pull/1228) 已合并。ApplyRawPatch 消费唯一 helper，保护必需本地 API、统计与中心管理的身份关系，合法高级字段保留，冲突返回字段错误和 nil。PM 原验收包含 Go1.27.1 定向测试与官方 Xray26.7.28 的配置/实际 StatsService、HandlerService 验证；本轮只核对交付与验收证据，不替 PM 重新终验。详见 [PM06](../pm/PM06/README.md)及其任务。
- **稳定身份与管理 API**：C17-F02 [#1212](https://github.com/wcyws/xui/pull/1212) 同次输出真实入站 JSON、持久 ClientID/CoreEmail 与精确成员映射；C17-F06 [#1216](https://github.com/wcyws/xui/pull/1216) 提供显式 loopback 管理 API 与前置规则片段。既有独立官方 Core 验证见[编译交接](SUPERVISOR_HANDOFF_2026-09-13_COMPILER.md)。
- **VLESS 认证移除**：N04-F08 [#1200](https://github.com/wcyws/xui/pull/1200) 与真实消费者 N06-F06 [#1205](https://github.com/wcyws/xui/pull/1205) 已交付；仅对给定真实 email/tag 执行热移除，不承诺存量连接全部断开或完整额度执行。
- **单运行配置基础**：Bundle v2/直接消费者 #1172、候选/Bundle检查 #1174/#1176、单运行状态存取及 IPC/PM09 读取 #1184、服务绑定 #1194 和 Core 启动原语 #1190 已交付。字段/接口及最小验证继续由 [PM07](../pm/PM07/README.md)、[PM08](../pm/PM08/README.md)持有；这些基础能力不等于完整 Apply。
- 文档全面集成 #1168 与后续参考优先/身份批准规则已进入主线；[审查范围](REVIEW_PROGRESS.md)只证明报告中的实际阅读和验证，不代表全产品完成。

## 尚未闭合与下一依赖

1. **完整配置编译**：PM06 C17-F01 CompileNode 尚未实现；须装配既有编译片段、调用 patch 保护并返回同次最终 JSON 和完整身份映射。不能把 C17-F07 成功当成完整编译结果。
2. **策略与资格**：PM10 C23-F09 要消费同次最终编译产物、冻结身份及资格；N06-F01/F05 的评估/执行、跨节点用户贡献入账与资格同步、生产 Agent composition 仍未闭合。节点 counter/collection-policy 已有，不能再次写成持久层整体缺失。
3. **真正部署生效**：PM07/08 的 revision/Bundle 绑定、N07-F04/N08-F06、限制重施加及真实运行记录仍未闭合；N07-F08 缺可信 revision 来源。中心必须按真实节点运行结果推进已应用状态，unknown、上传、语法检查或 policy 落库都不是 Apply 成功。

上述以 current catalog、PM README 和当前代码核对，是能力缺口而非自动派遣队列。恢复收口后优先核对 C17-F01 的完整 provider/consumer 和当前合同，再由 owning PM 处理依赖闭合的最小任务；真实跨 PM 冲突才使用 Reviewer。没有新增产品裁决待用户回答。临时官方 Core 验证不代表真实 systemd 节点部署、HY2 enforcement 或完整产品端到端可用。

## 裁决与保全

中心保存/显式 Push、节点单运行配置、节点额度独立和用户额度跨节点、离线继续服务与补账、高级 patch 不改受管用户/认证关系均沿用 [PRODUCT](PRODUCT.md)。已批准并完成的旧 Bundle/A-B 状态迁移不重问；整个数据库、物理配置/二进制和失败恢复删除未授权。Zcode 未启用，历史 Zcode/Dependabot Open PR 不作为本次恢复任务。

共享 `/work/xui` 的 HEAD 保持 `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，它不是产品最新基线。原 index 与已有成果保全；仅更新本 Supervisor 权属 current/原文/交接，通过独立 index 集成，不 reset/clean/checkout/merge/rebase 共享工作树。前任 c002 保留，其他历史 worktree 不清理。

本次原文档备份和 fresh 证据位于 `/home/capi/.codex/task-artifacts/xui-supervisor-recovery-20260913-01a09a65`。此前指定保全包继续保留，存在性在使用前核对，不从旧文档推断资源仍在。当前工具链位置由 owning PM 使用前自行核验。
