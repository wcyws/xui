# XUI 当前状态

更新时间：2026-09-13。以下为 Supervisor 最近核对的高层事实；Git/GitHub/Role 与代码使用前仍须 fresh 查询。

## 当前量化与活动任务

工程实现进度估算约30%；当前534个Function/1571功能点中，181项/479点可定位主线实现，点数覆盖30.5%。详见[口径与逐项证据](PROGRESS_2026-09-13.md)；完整编译/Apply/资格执行未闭环，不把实现覆盖称为端到端完成。

已直接创建新的正式 PM06 `01a09a7a-8869-7e92-929a-246f947c2d3c`（assigned `9bf2/xui`）推进唯一 C17-F10 BuildCompileTrace。create 返回排队回执后，实际 list/wait 确认 active；真实 rollout Astra medium、danger-full-access/never，已回报自身工作区与fresh主线1937b736一致，无重复Issue。C17-F01仍依赖该未实现的追踪结果，不跳过依赖进入总装配。由PM冻结最小合同、创建唯一Worker并管理验收/合并/收口，Supervisor继续高层监控。

用户明确无需再次批准任务创建；创建失败且无任何回复立即停止创建，不反复新建。PM已在启动提示收到同一规则。此时仍有待返回PM，不以本次量化汇报作为停点。PM已创建唯一Worker并验证启动，C17-F10唯一Issue为#1231；产品实现/验收由PM处理，唯一草稿PR为#1233。

## 当前 Zcode 判断

PM本次自然调度回执：`Zcode: none(#291完整编译及最终输出尚未验收；#287只补既有Reference证据，无新增ID)`。Supervisor已fresh核对相关Issue与主线；PM收口时再次判断。职责只认[协作协议](ZCODE_COLLABORATION.md)，本轮入口修订证据见[报告](PROGRESS_2026-09-13.md#zcode-职责与文档复核)。

## 接管结果

Supervisor `01a09a65-32e3-7830-890c-62247d25832b` 已接替前任，assigned `/work/xui`，Astra medium、完全访问/never和当前用户环境已核验。前任Supervisor及C17-F07 PM已最终收口并归档；#1229 CLOSED、#1230 MERGED1937b736。C17-F07合并树与独立验收一致，[#298最终证据](https://github.com/wcyws/xui/issues/298#issuecomment-5652852426)已回读。资源保全和来源不明的目录缺失详情见[接管记录](SUPERVISOR_HANDOFF_2026-09-13_RAW_PATCH.md)。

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

上述以 current catalog、PM README 和当前代码核对，是能力缺口而非自动派遣队列。C17-F10完成后核对 C17-F01 的完整 provider/consumer 和当前合同，由 owning PM 处理依赖闭合的下一项；真实跨 PM 冲突才使用 Reviewer。没有新增产品裁决待用户回答。临时官方 Core 验证不代表真实 systemd 节点部署、HY2 enforcement 或完整产品端到端可用。

## 裁决与保全

中心保存/显式 Push、节点单运行配置、节点额度独立和用户额度跨节点、离线继续服务与补账、高级 patch 不改受管用户/认证关系均沿用 [PRODUCT](PRODUCT.md)。已批准并完成的旧 Bundle/A-B 状态迁移不重问；整个数据库、物理配置/二进制和失败恢复删除未授权。Zcode 公开异步接口按既有协议运行，历史 Zcode/Dependabot Open PR 不自动恢复为新任务。PM自然判断相关Reserve，Supervisor核验短回执，不专门找活。

共享 `/work/xui` 的 HEAD 保持 `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，它不是产品最新基线。原 index 与已有成果保全；仅更新本 Supervisor 权属 current/原文/交接，通过独立 index 集成，不 reset/clean/checkout/merge/rebase 共享工作树。前任 c002 保留，其他历史 worktree 不清理。

本次原文档备份和 fresh 证据位于 `/home/capi/.codex/task-artifacts/xui-supervisor-recovery-20260913-01a09a65`。此前指定保全包继续保留，存在性在使用前核对，不从旧文档推断资源仍在。当前工具链位置由 owning PM 使用前自行核验。
